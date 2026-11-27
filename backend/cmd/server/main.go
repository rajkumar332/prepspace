package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
	"github.com/joho/godotenv"
	"prepspace/backend/internal/config"
	"prepspace/backend/internal/db"
	dbgen "prepspace/backend/internal/db/generated"
	"prepspace/backend/internal/handler"
	authmw "prepspace/backend/internal/middleware"
	migrationsembed "prepspace/backend/migrations_embed"
)

func corsMiddleware(allowedOrigin string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if allowedOrigin != "" && origin == allowedOrigin {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
				w.Header().Set("Vary", "Origin")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func structuredLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ww := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)
		start := time.Now()
		next.ServeHTTP(ww, r)
		slog.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", ww.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", chimiddleware.GetReqID(r.Context()),
		)
	})
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	if err := godotenv.Load(); err != nil {
		slog.Info("no .env file found, using environment variables")
	}

	cfg := config.Load()

	// Warn loudly about insecure defaults so they're never silently used in prod.
	if cfg.SessionSecret == "" || cfg.SessionSecret == "change-me-in-production" {
		slog.Warn("SESSION_SECRET is using an insecure default — set a strong random secret in production")
	}
	if cfg.AllowedOrigin != "" && !cfg.CookieSecure {
		slog.Warn("COOKIE_SECURE is false but ALLOWED_ORIGIN is set — cross-origin sessions will be blocked by browsers in production; set COOKIE_SECURE=true")
	}

	ctx := context.Background()
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.RunMigrations(cfg.DatabaseURL, migrationsembed.FS); err != nil {
		slog.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}
	slog.Info("migrations applied")

	queries := dbgen.New(pool)
	authHandler := handler.NewAuthHandler(queries, cfg.CookieSecure)
	workspaceHandler := handler.NewWorkspaceHandler(queries)
	sectionHandler := handler.NewSectionHandler(queries)
	tileHandler := handler.NewTileHandler(queries)
	noteHandler := handler.NewNoteHandler(queries)
	referenceHandler := handler.NewReferenceHandler(queries)
	taskHandler := handler.NewTaskHandler(queries)
	codingHandler := handler.NewCodingHandler(queries)
	attachmentHandler := handler.NewAttachmentHandler(queries)
	searchHandler := handler.NewSearchHandler(queries)
	progressHandler := handler.NewProgressHandler(queries)

	r := chi.NewRouter()
	r.Use(corsMiddleware(cfg.AllowedOrigin))
	r.Use(structuredLogger)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.RequestID)

	r.Get("/health", handler.Health)

	r.Route("/api", func(r chi.Router) {
		// 5 registration attempts per IP per hour — prevents email enumeration and account flooding.
		r.With(httprate.LimitByIP(5, time.Hour)).Post("/auth/register", authHandler.Register)
		// 10 login attempts per IP per 15 minutes — brute-force protection.
		r.With(httprate.LimitByIP(10, 15*time.Minute)).Post("/auth/login", authHandler.Login)
		r.Post("/auth/logout", authHandler.Logout)

		r.Group(func(r chi.Router) {
			r.Use(authmw.RequireAuth(queries))
			r.Get("/workspaces", workspaceHandler.List)
			r.Post("/workspaces", workspaceHandler.Create)
			r.Get("/workspaces/{id}", workspaceHandler.Get)
			r.Put("/workspaces/{id}", workspaceHandler.Update)
			r.Delete("/workspaces/{id}", workspaceHandler.Delete)

			r.Route("/workspaces/{wsId}/sections", func(r chi.Router) {
				r.Get("/", sectionHandler.List)
				r.Post("/", sectionHandler.Create)
				r.Post("/reorder", sectionHandler.Reorder)
				r.Put("/{id}", sectionHandler.Update)
				r.Delete("/{id}", sectionHandler.Delete)
			})

			r.Route("/workspaces/{wsId}/tiles", func(r chi.Router) {
				r.Get("/", tileHandler.List)
				r.Post("/", tileHandler.Create)
				r.Post("/reorder", tileHandler.Reorder)
				r.Get("/{id}", tileHandler.Get)
				r.Put("/{id}", tileHandler.Update)
				r.Delete("/{id}", tileHandler.Delete)
				r.Post("/{id}/move", tileHandler.Move)
			})

			r.Get("/search", searchHandler.Search)
			r.Get("/progress", progressHandler.Progress)
			r.Get("/progress/recent", progressHandler.Recent)

			r.Route("/workspaces/{wsId}/tiles/{tileId}/notes", func(r chi.Router) {
				r.Get("/", noteHandler.List)
				r.Post("/", noteHandler.Create)
				r.Put("/{id}", noteHandler.Update)
				r.Delete("/{id}", noteHandler.Delete)
				r.Post("/{id}/pin", noteHandler.TogglePin)
			})
			r.Route("/workspaces/{wsId}/tiles/{tileId}/references", func(r chi.Router) {
				r.Get("/", referenceHandler.List)
				r.Post("/", referenceHandler.Create)
				r.Put("/{id}", referenceHandler.Update)
				r.Delete("/{id}", referenceHandler.Delete)
			})
			r.Route("/workspaces/{wsId}/tiles/{tileId}/tasks", func(r chi.Router) {
				r.Get("/", taskHandler.List)
				r.Post("/", taskHandler.Create)
				r.Put("/{id}", taskHandler.Update)
				r.Delete("/{id}", taskHandler.Delete)
				r.Post("/{id}/toggle", taskHandler.Toggle)
			})
			r.Route("/workspaces/{wsId}/tiles/{tileId}/coding", func(r chi.Router) {
				r.Get("/", codingHandler.List)
				r.Post("/", codingHandler.Create)
				r.Put("/{id}", codingHandler.Update)
				r.Delete("/{id}", codingHandler.Delete)
				r.Get("/{id}/testcases", codingHandler.ListTestCases)
				r.Post("/{id}/testcases", codingHandler.CreateTestCase)
				r.Delete("/{id}/testcases/{tcId}", codingHandler.DeleteTestCase)
			})
			r.Route("/workspaces/{wsId}/tiles/{tileId}/attachments", func(r chi.Router) {
				r.Get("/", attachmentHandler.List)
				r.Post("/", attachmentHandler.Upload)
				r.Get("/{id}/download", attachmentHandler.Download)
				r.Delete("/{id}", attachmentHandler.Delete)
			})
		})
	})

	addr := fmt.Sprintf(":%s", cfg.Port)
	slog.Info("server listening", "addr", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}
}
