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

type ReferenceHandler struct {
	queries *db.Queries
}

func NewReferenceHandler(queries *db.Queries) *ReferenceHandler {
	return &ReferenceHandler{queries: queries}
}

type referenceResponse struct {
	ID          string `json:"id"`
	TileID      string `json:"tileId"`
	URL         string `json:"url"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Source      string `json:"source"`
	Important   bool   `json:"important"`
	Reviewed    bool   `json:"reviewed"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

func toReferenceResponse(r db.TileReference) referenceResponse {
	return referenceResponse{
		ID:          r.ID.String(),
		TileID:      r.TileID.String(),
		URL:         r.URL,
		Title:       r.Title,
		Description: r.Description,
		Source:      r.Source,
		Important:   r.Important,
		Reviewed:    r.Reviewed,
		CreatedAt:   r.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   r.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func (h *ReferenceHandler) getTileID(r *http.Request, userID uuid.UUID) (uuid.UUID, uuid.UUID, error) {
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

func (h *ReferenceHandler) List(w http.ResponseWriter, r *http.Request) {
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
	refs, err := h.queries.ListReferencesByTile(r.Context(), tileID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list references")
		return
	}
	resp := make([]referenceResponse, len(refs))
	for i, ref := range refs {
		resp[i] = toReferenceResponse(ref)
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *ReferenceHandler) Create(w http.ResponseWriter, r *http.Request) {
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
		URL         string `json:"url"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Source      string `json:"source"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
		writeError(w, http.StatusBadRequest, "url is required")
		return
	}
	ref, err := h.queries.CreateReference(r.Context(), tileID, req.URL, req.Title, req.Description, req.Source)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create reference")
		return
	}
	writeJSON(w, http.StatusCreated, toReferenceResponse(ref))
}

func (h *ReferenceHandler) Update(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusBadRequest, "invalid reference id")
		return
	}
	var req struct {
		URL         string `json:"url"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Source      string `json:"source"`
		Important   bool   `json:"important"`
		Reviewed    bool   `json:"reviewed"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	ref, err := h.queries.UpdateReference(r.Context(), req.URL, req.Title, req.Description, req.Source, req.Important, req.Reviewed, id, tileID)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeError(w, http.StatusNotFound, "reference not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to update reference")
		return
	}
	writeJSON(w, http.StatusOK, toReferenceResponse(ref))
}

func (h *ReferenceHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusBadRequest, "invalid reference id")
		return
	}
	if err := h.queries.DeleteReference(r.Context(), id, tileID); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeError(w, http.StatusNotFound, "reference not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete reference")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
