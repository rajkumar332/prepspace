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

type TileHandler struct {
	queries *db.Queries
}

func NewTileHandler(queries *db.Queries) *TileHandler {
	return &TileHandler{queries: queries}
}

var validTileClassifications = map[string]bool{
	"general": true, "coding": true, "resource": true, "revision": true, "project": true,
}
var validTileStatuses = map[string]bool{
	"not_started": true, "in_progress": true, "completed": true, "needs_revision": true,
}

type tileResponse struct {
	ID             string  `json:"id"`
	WorkspaceID    string  `json:"workspaceId"`
	SectionID      *string `json:"sectionId"`
	Title          string  `json:"title"`
	Description    string  `json:"description"`
	Classification string  `json:"classification"`
	Status         string  `json:"status"`
	Position       float64 `json:"position"`
	CreatedAt      string  `json:"createdAt"`
	UpdatedAt      string  `json:"updatedAt"`
}

func toTileResponse(t db.Tile) tileResponse {
	resp := tileResponse{
		ID:             t.ID.String(),
		WorkspaceID:    t.WorkspaceID.String(),
		Title:          t.Title,
		Description:    t.Description,
		Classification: string(t.Classification),
		Status:         string(t.Status),
		Position:       t.Position,
		CreatedAt:      t.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:      t.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if t.SectionID != nil {
		s := t.SectionID.String()
		resp.SectionID = &s
	}
	return resp
}

func (h *TileHandler) getWorkspaceID(r *http.Request, userID uuid.UUID) (uuid.UUID, error) {
	wsIDStr := chi.URLParam(r, "wsId")
	wsID, err := uuid.Parse(wsIDStr)
	if err != nil {
		return uuid.UUID{}, err
	}
	_, err = h.queries.GetWorkspace(r.Context(), wsID, userID)
	return wsID, err
}

func (h *TileHandler) List(w http.ResponseWriter, r *http.Request) {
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
	tiles, err := h.queries.ListTilesByWorkspace(r.Context(), wsID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list tiles")
		return
	}
	resp := make([]tileResponse, len(tiles))
	for i, t := range tiles {
		resp[i] = toTileResponse(t)
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *TileHandler) Create(w http.ResponseWriter, r *http.Request) {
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
		Title          string  `json:"title"`
		Description    string  `json:"description"`
		Classification string  `json:"classification"`
		SectionID      *string `json:"sectionId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	classification := db.TileClassificationGeneral
	if req.Classification != "" {
		if !validTileClassifications[req.Classification] {
			writeError(w, http.StatusBadRequest, "invalid classification")
			return
		}
		classification = db.TileClassification(req.Classification)
	}
	var sectionID *uuid.UUID
	if req.SectionID != nil && *req.SectionID != "" {
		parsed, err := uuid.Parse(*req.SectionID)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid sectionId")
			return
		}
		sectionID = &parsed
	}
	t, err := h.queries.CreateTile(r.Context(), wsID, sectionID, req.Title, req.Description, classification)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create tile")
		return
	}
	writeJSON(w, http.StatusCreated, toTileResponse(t))
}

func (h *TileHandler) Get(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusBadRequest, "invalid tile id")
		return
	}
	t, err := h.queries.GetTile(r.Context(), id, wsID)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeError(w, http.StatusNotFound, "tile not found")
			return
		}
		writeError(w, http.StatusNotFound, "tile not found")
		return
	}
	writeJSON(w, http.StatusOK, toTileResponse(t))
}

func (h *TileHandler) Update(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusBadRequest, "invalid tile id")
		return
	}
	var req struct {
		Title          string `json:"title"`
		Description    string `json:"description"`
		Classification string `json:"classification"`
		Status         string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	classification := db.TileClassificationGeneral
	if req.Classification != "" {
		if !validTileClassifications[req.Classification] {
			writeError(w, http.StatusBadRequest, "invalid classification")
			return
		}
		classification = db.TileClassification(req.Classification)
	}
	status := db.TileStatusNotStarted
	if req.Status != "" {
		if !validTileStatuses[req.Status] {
			writeError(w, http.StatusBadRequest, "invalid status")
			return
		}
		status = db.TileStatus(req.Status)
	}
	t, err := h.queries.UpdateTile(r.Context(), req.Title, req.Description, classification, status, id, wsID)
	if err != nil {
		writeError(w, http.StatusNotFound, "tile not found")
		return
	}
	writeJSON(w, http.StatusOK, toTileResponse(t))
}

func (h *TileHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusBadRequest, "invalid tile id")
		return
	}
	if err := h.queries.DeleteTile(r.Context(), id, wsID); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeError(w, http.StatusNotFound, "tile not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete tile")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *TileHandler) Move(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusBadRequest, "invalid tile id")
		return
	}
	var req struct {
		SectionID *string `json:"sectionId"`
		Position  float64 `json:"position"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	var sectionID *uuid.UUID
	if req.SectionID != nil && *req.SectionID != "" {
		parsed, err := uuid.Parse(*req.SectionID)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid sectionId")
			return
		}
		sectionID = &parsed
	}
	if err := h.queries.MoveTile(r.Context(), sectionID, req.Position, id, wsID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to move tile")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *TileHandler) Reorder(w http.ResponseWriter, r *http.Request) {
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
	_ = wsID
	var items []struct {
		ID        string  `json:"id"`
		SectionID *string `json:"sectionId"`
		Position  float64 `json:"position"`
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
			writeError(w, http.StatusBadRequest, "invalid tile id")
			return
		}
		var sectionID *uuid.UUID
		if item.SectionID != nil && *item.SectionID != "" {
			parsed, err := uuid.Parse(*item.SectionID)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid sectionId")
				return
			}
			sectionID = &parsed
		}
		if err := h.queries.MoveTile(r.Context(), sectionID, item.Position, id, wsID); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to reorder tile")
			return
		}
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to commit transaction")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
