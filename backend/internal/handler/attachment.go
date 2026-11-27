package handler

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	db "prepspace/backend/internal/db/generated"
	"prepspace/backend/internal/middleware"
)

// allowedMimeTypes is a strict allowlist; anything else is rejected.
var allowedMimeTypes = map[string]bool{
	"image/jpeg":      true,
	"image/png":       true,
	"image/gif":       true,
	"image/webp":      true,
	"application/pdf": true,
	"text/plain":      true,
}

const maxUploadBytes = 50 << 20 // 50 MB

// sanitizeFilename strips characters that could break Content-Disposition headers.
func sanitizeFilename(name string) string {
	name = filepath.Base(name)
	name = strings.ReplaceAll(name, `"`, "")
	name = strings.ReplaceAll(name, "\n", "")
	name = strings.ReplaceAll(name, "\r", "")
	if name == "" || name == "." {
		name = "file"
	}
	return name
}

type AttachmentHandler struct {
	queries   *db.Queries
	uploadsDir string
}

func NewAttachmentHandler(queries *db.Queries) *AttachmentHandler {
	return &AttachmentHandler{queries: queries, uploadsDir: "./uploads"}
}

type attachmentResponse struct {
	ID           string `json:"id"`
	TileID       string `json:"tileId"`
	OriginalName string `json:"originalName"`
	MimeType     string `json:"mimeType"`
	SizeBytes    int64  `json:"sizeBytes"`
	CreatedAt    string `json:"createdAt"`
}

func toAttachmentResponse(a db.Attachment) attachmentResponse {
	return attachmentResponse{
		ID:           a.ID.String(),
		TileID:       a.TileID.String(),
		OriginalName: a.OriginalName,
		MimeType:     a.MimeType,
		SizeBytes:    a.SizeBytes,
		CreatedAt:    a.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func (h *AttachmentHandler) getTileID(r *http.Request, userID uuid.UUID) (uuid.UUID, uuid.UUID, error) {
	wsIDStr := chi.URLParam(r, "wsId")
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return uuid.UUID{}, uuid.UUID{}, err
	}
	_, err = h.queries.GetWorkspace(r.Context(), wsID, userID)
	if err != nil {
		return uuid.UUID{}, uuid.UUID{}, err
	}
	tileIDStr := chi.URLParam(r, "tileId")
	tileID, err := uuid.Parse(tileIDStr)
	if err != nil {
		return uuid.UUID{}, uuid.UUID{}, err
	}
	_, err = h.queries.GetTile(r.Context(), tileID, wsID)
	return wsID, tileID, err
}

func (h *AttachmentHandler) List(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUser(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	_, tileID, err := h.getTileID(r, user.ID)
	if err != nil {
		writeError(w, http.StatusNotFound, "tile not found")
		return
	}
	attachments, err := h.queries.ListAttachmentsByTile(r.Context(), tileID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list attachments")
		return
	}
	resp := make([]attachmentResponse, len(attachments))
	for i, a := range attachments {
		resp[i] = toAttachmentResponse(a)
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *AttachmentHandler) Upload(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUser(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	_, tileID, err := h.getTileID(r, user.ID)
	if err != nil {
		writeError(w, http.StatusNotFound, "tile not found")
		return
	}

	// Cap total request body to prevent DoS via large uploads.
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "file too large or invalid form")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "file is required")
		return
	}
	defer file.Close()

	// Detect actual MIME type from file bytes (don't trust the client header).
	buf := make([]byte, 512)
	n, _ := file.Read(buf)
	mimeType := http.DetectContentType(buf[:n])
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to process file")
		return
	}
	if !allowedMimeTypes[mimeType] {
		writeError(w, http.StatusBadRequest, "file type not allowed")
		return
	}

	safeFilename := sanitizeFilename(header.Filename)
	dir := filepath.Join(h.uploadsDir, tileID.String())
	if err := os.MkdirAll(dir, 0755); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create upload directory")
		return
	}

	fileID := uuid.New()
	storedName := fmt.Sprintf("%s_%s", fileID.String(), safeFilename)
	destPath := filepath.Join(dir, storedName)

	dst, err := os.Create(destPath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create file")
		return
	}
	defer dst.Close()

	size, err := io.Copy(dst, file)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save file")
		return
	}

	attachment, err := h.queries.CreateAttachment(r.Context(), tileID, destPath, safeFilename, mimeType, size)
	if err != nil {
		os.Remove(destPath)
		writeError(w, http.StatusInternalServerError, "failed to record attachment")
		return
	}

	writeJSON(w, http.StatusCreated, toAttachmentResponse(attachment))
}

func (h *AttachmentHandler) Download(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUser(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	_, tileID, err := h.getTileID(r, user.ID)
	if err != nil {
		writeError(w, http.StatusNotFound, "tile not found")
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid attachment id")
		return
	}
	attachment, err := h.queries.GetAttachment(r.Context(), id, tileID)
	if err != nil {
		writeError(w, http.StatusNotFound, "attachment not found")
		return
	}

	f, err := os.Open(attachment.Filename)
	if err != nil {
		writeError(w, http.StatusNotFound, "file not found on disk")
		return
	}
	defer f.Close()

	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, sanitizeFilename(attachment.OriginalName)))
	w.Header().Set("Content-Type", attachment.MimeType)
	io.Copy(w, f)
}

func (h *AttachmentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUser(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	_, tileID, err := h.getTileID(r, user.ID)
	if err != nil {
		writeError(w, http.StatusNotFound, "tile not found")
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid attachment id")
		return
	}
	attachment, err := h.queries.GetAttachment(r.Context(), id, tileID)
	if err != nil {
		writeError(w, http.StatusNotFound, "attachment not found")
		return
	}
	if err := h.queries.DeleteAttachment(r.Context(), id, tileID); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeError(w, http.StatusNotFound, "attachment not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete attachment")
		return
	}
	os.Remove(attachment.Filename)
	w.WriteHeader(http.StatusNoContent)
}
