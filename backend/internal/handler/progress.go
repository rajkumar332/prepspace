package handler

import (
	"net/http"

	db "prepspace/backend/internal/db/generated"
	"prepspace/backend/internal/middleware"
)

type ProgressHandler struct {
	queries *db.Queries
}

func NewProgressHandler(queries *db.Queries) *ProgressHandler {
	return &ProgressHandler{queries: queries}
}

type workspaceProgressResponse struct {
	WorkspaceID    string `json:"workspaceId"`
	WorkspaceName  string `json:"workspaceName"`
	TotalTiles     int64  `json:"totalTiles"`
	CompletedTiles int64  `json:"completedTiles"`
	TotalTasks     int64  `json:"totalTasks"`
	CompletedTasks int64  `json:"completedTasks"`
	TotalCoding    int64  `json:"totalCoding"`
	SolvedCoding   int64  `json:"solvedCoding"`
}

type recentTileResponse struct {
	ID            string `json:"id"`
	WorkspaceID   string `json:"workspaceId"`
	WorkspaceName string `json:"workspaceName"`
	Title         string `json:"title"`
	Status        string `json:"status"`
	UpdatedAt     string `json:"updatedAt"`
}

func (h *ProgressHandler) Progress(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUser(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	progresses, err := h.queries.GetWorkspaceProgress(r.Context(), user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get progress")
		return
	}
	resp := make([]workspaceProgressResponse, len(progresses))
	for i, p := range progresses {
		resp[i] = workspaceProgressResponse{
			WorkspaceID:    p.WorkspaceID.String(),
			WorkspaceName:  p.WorkspaceName,
			TotalTiles:     p.TotalTiles,
			CompletedTiles: p.CompletedTiles,
			TotalTasks:     p.TotalTasks,
			CompletedTasks: p.CompletedTasks,
			TotalCoding:    p.TotalCoding,
			SolvedCoding:   p.SolvedCoding,
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *ProgressHandler) Recent(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUser(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	tiles, err := h.queries.GetRecentTiles(r.Context(), user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get recent tiles")
		return
	}
	resp := make([]recentTileResponse, len(tiles))
	for i, t := range tiles {
		resp[i] = recentTileResponse{
			ID:            t.ID.String(),
			WorkspaceID:   t.WorkspaceID.String(),
			WorkspaceName: t.WorkspaceName,
			Title:         t.Title,
			Status:        string(t.Status),
			UpdatedAt:     t.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
	}
	writeJSON(w, http.StatusOK, resp)
}
