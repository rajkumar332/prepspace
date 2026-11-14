package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	db "prepspace/backend/internal/db/generated"
	"prepspace/backend/internal/middleware"
)

type TaskHandler struct {
	queries *db.Queries
}

func NewTaskHandler(queries *db.Queries) *TaskHandler {
	return &TaskHandler{queries: queries}
}

type taskResponse struct {
	ID          string  `json:"id"`
	TileID      string  `json:"tileId"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Done        bool    `json:"done"`
	Priority    string  `json:"priority"`
	DueDate     *string `json:"dueDate"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}

func toTaskResponse(t db.Task) taskResponse {
	resp := taskResponse{
		ID:          t.ID.String(),
		TileID:      t.TileID.String(),
		Title:       t.Title,
		Description: t.Description,
		Done:        t.Done,
		Priority:    string(t.Priority),
		CreatedAt:   t.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   t.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if t.DueDate != nil {
		s := t.DueDate.Format("2006-01-02")
		resp.DueDate = &s
	}
	return resp
}

func (h *TaskHandler) getTileID(r *http.Request, userID uuid.UUID) (uuid.UUID, uuid.UUID, error) {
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

func parseDueDate(s string) *time.Time {
	if s == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil
	}
	return &t
}

func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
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
	tasks, err := h.queries.ListTasksByTile(r.Context(), tileID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list tasks")
		return
	}
	resp := make([]taskResponse, len(tasks))
	for i, t := range tasks {
		resp[i] = toTaskResponse(t)
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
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
	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Priority    string `json:"priority"`
		DueDate     string `json:"dueDate"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	priority := db.TaskPriorityMedium
	if req.Priority != "" {
		priority = db.TaskPriority(req.Priority)
	}
	task, err := h.queries.CreateTask(r.Context(), tileID, req.Title, req.Description, priority, parseDueDate(req.DueDate))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create task")
		return
	}
	writeJSON(w, http.StatusCreated, toTaskResponse(task))
}

func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusBadRequest, "invalid task id")
		return
	}
	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Priority    string `json:"priority"`
		DueDate     string `json:"dueDate"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	priority := db.TaskPriorityMedium
	if req.Priority != "" {
		priority = db.TaskPriority(req.Priority)
	}
	task, err := h.queries.UpdateTask(r.Context(), req.Title, req.Description, priority, parseDueDate(req.DueDate), id, tileID)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeError(w, http.StatusNotFound, "task not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to update task")
		return
	}
	writeJSON(w, http.StatusOK, toTaskResponse(task))
}

func (h *TaskHandler) Toggle(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusBadRequest, "invalid task id")
		return
	}
	task, err := h.queries.ToggleTask(r.Context(), id, tileID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to toggle task")
		return
	}
	writeJSON(w, http.StatusOK, toTaskResponse(task))
}

func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusBadRequest, "invalid task id")
		return
	}
	if err := h.queries.DeleteTask(r.Context(), id, tileID); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeError(w, http.StatusNotFound, "task not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete task")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
