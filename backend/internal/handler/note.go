package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	db "prepspace/backend/internal/db/generated"
	"prepspace/backend/internal/middleware"
)

type NoteHandler struct {
	queries *db.Queries
}

func NewNoteHandler(queries *db.Queries) *NoteHandler {
	return &NoteHandler{queries: queries}
}

type noteResponse struct {
	ID        string `json:"id"`
	TileID    string `json:"tileId"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Pinned    bool   `json:"pinned"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

func toNoteResponse(n db.Note) noteResponse {
	return noteResponse{
		ID:        n.ID.String(),
		TileID:    n.TileID.String(),
		Title:     n.Title,
		Content:   n.Content,
		Pinned:    n.Pinned,
		CreatedAt: n.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: n.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func (h *NoteHandler) getTileID(r *http.Request, userID uuid.UUID) (uuid.UUID, uuid.UUID, error) {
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

func (h *NoteHandler) List(w http.ResponseWriter, r *http.Request) {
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
	notes, err := h.queries.ListNotesByTile(r.Context(), tileID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list notes")
		return
	}
	resp := make([]noteResponse, len(notes))
	for i, n := range notes {
		resp[i] = toNoteResponse(n)
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *NoteHandler) Create(w http.ResponseWriter, r *http.Request) {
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
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	note, err := h.queries.CreateNote(r.Context(), tileID, req.Title, req.Content)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create note")
		return
	}
	writeJSON(w, http.StatusCreated, toNoteResponse(note))
}

func (h *NoteHandler) Update(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusBadRequest, "invalid note id")
		return
	}
	var req struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	note, err := h.queries.UpdateNote(r.Context(), req.Title, req.Content, id, tileID)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeError(w, http.StatusNotFound, "note not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to update note")
		return
	}
	writeJSON(w, http.StatusOK, toNoteResponse(note))
}

func (h *NoteHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusBadRequest, "invalid note id")
		return
	}
	if err := h.queries.DeleteNote(r.Context(), id, tileID); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeError(w, http.StatusNotFound, "note not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete note")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *NoteHandler) TogglePin(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusBadRequest, "invalid note id")
		return
	}
	note, err := h.queries.ToggleNotePin(r.Context(), id, tileID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to toggle pin")
		return
	}
	writeJSON(w, http.StatusOK, toNoteResponse(note))
}
