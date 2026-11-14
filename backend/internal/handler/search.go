package handler

import (
	"net/http"

	db "prepspace/backend/internal/db/generated"
	"prepspace/backend/internal/middleware"
)

type SearchHandler struct {
	queries *db.Queries
}

func NewSearchHandler(queries *db.Queries) *SearchHandler {
	return &SearchHandler{queries: queries}
}

type searchResultResponse struct {
	Type        string  `json:"type"`
	ID          string  `json:"id"`
	WorkspaceID string  `json:"workspaceId"`
	TileID      *string `json:"tileId"`
	Title       string  `json:"title"`
	Excerpt     string  `json:"excerpt"`
}

func (h *SearchHandler) Search(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUser(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	q := r.URL.Query().Get("q")
	if q == "" {
		writeJSON(w, http.StatusOK, []searchResultResponse{})
		return
	}

	results, err := h.queries.SearchAll(r.Context(), user.ID, q)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "search failed")
		return
	}

	resp := make([]searchResultResponse, len(results))
	for i, r := range results {
		sr := searchResultResponse{
			Type:        string(r.Type),
			ID:          r.ID.String(),
			WorkspaceID: r.WorkspaceID.String(),
			Title:       r.Title,
			Excerpt:     r.Excerpt,
		}
		if r.TileID != nil {
			s := r.TileID.String()
			sr.TileID = &s
		}
		resp[i] = sr
	}
	writeJSON(w, http.StatusOK, resp)
}
