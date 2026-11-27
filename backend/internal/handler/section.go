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

type SectionHandler struct {
	queries *db.Queries
}

func NewSectionHandler(queries *db.Queries) *SectionHandler {
	return &SectionHandler{queries: queries}
}

type sectionResponse struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspaceId"`
	Name        string `json:"name"`
	Position    float64 `json:"position"`
	Collapsed   bool   `json:"collapsed"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

func toSectionResponse(s db.Section) sectionResponse {
	return sectionResponse{
		ID:          s.ID.String(),
		WorkspaceID: s.WorkspaceID.String(),
		Name:        s.Name,
		Position:    s.Position,
		Collapsed:   s.Collapsed,
		CreatedAt:   s.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   s.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func (h *SectionHandler) getWorkspaceID(r *http.Request, userID uuid.UUID) (uuid.UUID, error) {
	wsIDStr := chi.URLParam(r, "wsId")
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return uuid.UUID{}, err
	}
	_, err = h.queries.GetWorkspace(r.Context(), wsID, userID)
	return wsID, err
}

func (h *SectionHandler) List(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUser(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	wsID, err := h.getWorkspaceID(r, user.ID)
	if err != nil {
		writeError(w, http.StatusNotFound, "workspace not found")
		return
	}
	sections, err := h.queries.ListSectionsByWorkspace(r.Context(), wsID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list sections")
		return
	}
	resp := make([]sectionResponse, len(sections))
	for i, s := range sections {
		resp[i] = toSectionResponse(s)
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *SectionHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUser(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	wsID, err := h.getWorkspaceID(r, user.ID)
	if err != nil {
		writeError(w, http.StatusNotFound, "workspace not found")
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	s, err := h.queries.CreateSection(r.Context(), wsID, req.Name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create section")
		return
	}
	writeJSON(w, http.StatusCreated, toSectionResponse(s))
}

func (h *SectionHandler) Update(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUser(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	wsID, err := h.getWorkspaceID(r, user.ID)
	if err != nil {
		writeError(w, http.StatusNotFound, "workspace not found")
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid section id")
		return
	}
	var req struct {
		Name      string `json:"name"`
		Collapsed bool   `json:"collapsed"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	s, err := h.queries.UpdateSection(r.Context(), req.Name, req.Collapsed, id, wsID)
	if err != nil {
		writeError(w, http.StatusNotFound, "section not found")
		return
	}
	writeJSON(w, http.StatusOK, toSectionResponse(s))
}

func (h *SectionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUser(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	wsID, err := h.getWorkspaceID(r, user.ID)
	if err != nil {
		writeError(w, http.StatusNotFound, "workspace not found")
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid section id")
		return
	}
	if err := h.queries.DeleteSection(r.Context(), id, wsID); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeError(w, http.StatusNotFound, "section not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete section")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *SectionHandler) Reorder(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUser(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	wsID, err := h.getWorkspaceID(r, user.ID)
	if err != nil {
		writeError(w, http.StatusNotFound, "workspace not found")
		return
	}
	var items []struct {
		ID       string  `json:"id"`
		Position float64 `json:"position"`
	}
	if err := json.NewDecoder(r.Body).Decode(&items); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	tx, err := h.queries.BeginTx(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to begin transaction")
		return
	}
	defer tx.Rollback(r.Context())

	for _, item := range items {
		id, err := uuid.Parse(item.ID)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid section id")
			return
		}
		if err := h.queries.UpdateSectionPosition(r.Context(), item.Position, id, wsID); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to update position")
			return
		}
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to commit transaction")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
