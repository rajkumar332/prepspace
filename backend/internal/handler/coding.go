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

type CodingHandler struct {
	queries *db.Queries
}

func NewCodingHandler(queries *db.Queries) *CodingHandler {
	return &CodingHandler{queries: queries}
}

var validCodingDifficulties = map[string]bool{
	"easy": true, "medium": true, "hard": true,
}
var validCodingStatuses = map[string]bool{
	"not_started": true, "in_progress": true, "solved": true, "needs_revision": true,
}

type codingQuestionResponse struct {
	ID              string   `json:"id"`
	TileID          string   `json:"tileId"`
	Title           string   `json:"title"`
	Problem         string   `json:"problem"`
	Solution        string   `json:"solution"`
	Difficulty      string   `json:"difficulty"`
	Status          string   `json:"status"`
	Language        string   `json:"language"`
	Source          string   `json:"source"`
	Tags            []string `json:"tags"`
	TimeComplexity  string   `json:"timeComplexity"`
	SpaceComplexity string   `json:"spaceComplexity"`
	CreatedAt       string   `json:"createdAt"`
	UpdatedAt       string   `json:"updatedAt"`
}

func toCodingResponse(cq db.CodingQuestion) codingQuestionResponse {
	tags := cq.Tags
	if tags == nil {
		tags = []string{}
	}
	return codingQuestionResponse{
		ID:              cq.ID.String(),
		TileID:          cq.TileID.String(),
		Title:           cq.Title,
		Problem:         cq.Problem,
		Solution:        cq.Solution,
		Difficulty:      string(cq.Difficulty),
		Status:          string(cq.Status),
		Language:        cq.Language,
		Source:          cq.Source,
		Tags:            tags,
		TimeComplexity:  cq.TimeComplexity,
		SpaceComplexity: cq.SpaceComplexity,
		CreatedAt:       cq.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:       cq.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

type testCaseResponse struct {
	ID             string `json:"id"`
	QuestionID     string `json:"questionId"`
	Input          string `json:"input"`
	ExpectedOutput string `json:"expectedOutput"`
	CreatedAt      string `json:"createdAt"`
}

func toTestCaseResponse(tc db.TestCase) testCaseResponse {
	return testCaseResponse{
		ID:             tc.ID.String(),
		QuestionID:     tc.QuestionID.String(),
		Input:          tc.Input,
		ExpectedOutput: tc.ExpectedOutput,
		CreatedAt:      tc.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func (h *CodingHandler) getTileID(r *http.Request, userID uuid.UUID) (uuid.UUID, uuid.UUID, error) {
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

func (h *CodingHandler) List(w http.ResponseWriter, r *http.Request) {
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
	questions, err := h.queries.ListCodingQuestionsByTile(r.Context(), tileID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list questions")
		return
	}
	resp := make([]codingQuestionResponse, len(questions))
	for i, q := range questions {
		resp[i] = toCodingResponse(q)
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *CodingHandler) Create(w http.ResponseWriter, r *http.Request) {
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
		Title           string   `json:"title"`
		Problem         string   `json:"problem"`
		Solution        string   `json:"solution"`
		Difficulty      string   `json:"difficulty"`
		Language        string   `json:"language"`
		Source          string   `json:"source"`
		Tags            []string `json:"tags"`
		TimeComplexity  string   `json:"timeComplexity"`
		SpaceComplexity string   `json:"spaceComplexity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	difficulty := db.CodingDifficultyMedium
	if req.Difficulty != "" {
		if !validCodingDifficulties[req.Difficulty] {
			writeError(w, http.StatusBadRequest, "invalid difficulty")
			return
		}
		difficulty = db.CodingDifficulty(req.Difficulty)
	}
	language := "go"
	if req.Language != "" {
		language = req.Language
	}
	cq, err := h.queries.CreateCodingQuestion(r.Context(), tileID, req.Title, req.Problem, req.Solution, difficulty, language, req.Source, req.Tags, req.TimeComplexity, req.SpaceComplexity)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create question")
		return
	}
	writeJSON(w, http.StatusCreated, toCodingResponse(cq))
}

func (h *CodingHandler) Update(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusBadRequest, "invalid question id")
		return
	}
	var req struct {
		Title           string   `json:"title"`
		Problem         string   `json:"problem"`
		Solution        string   `json:"solution"`
		Difficulty      string   `json:"difficulty"`
		Status          string   `json:"status"`
		Language        string   `json:"language"`
		Source          string   `json:"source"`
		Tags            []string `json:"tags"`
		TimeComplexity  string   `json:"timeComplexity"`
		SpaceComplexity string   `json:"spaceComplexity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	difficulty := db.CodingDifficultyMedium
	if req.Difficulty != "" {
		if !validCodingDifficulties[req.Difficulty] {
			writeError(w, http.StatusBadRequest, "invalid difficulty")
			return
		}
		difficulty = db.CodingDifficulty(req.Difficulty)
	}
	status := db.CodingStatusNotStarted
	if req.Status != "" {
		if !validCodingStatuses[req.Status] {
			writeError(w, http.StatusBadRequest, "invalid status")
			return
		}
		status = db.CodingStatus(req.Status)
	}
	cq, err := h.queries.UpdateCodingQuestion(r.Context(), req.Title, req.Problem, req.Solution, difficulty, status, req.Language, req.Source, req.Tags, req.TimeComplexity, req.SpaceComplexity, id, tileID)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeError(w, http.StatusNotFound, "question not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to update question")
		return
	}
	writeJSON(w, http.StatusOK, toCodingResponse(cq))
}

func (h *CodingHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusBadRequest, "invalid question id")
		return
	}
	if err := h.queries.DeleteCodingQuestion(r.Context(), id, tileID); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeError(w, http.StatusNotFound, "question not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete question")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *CodingHandler) ListTestCases(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusBadRequest, "invalid question id")
		return
	}
	_, err = h.queries.GetCodingQuestion(r.Context(), id, tileID)
	if err != nil {
		writeError(w, http.StatusNotFound, "question not found")
		return
	}
	cases, err := h.queries.ListTestCasesByQuestion(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list test cases")
		return
	}
	resp := make([]testCaseResponse, len(cases))
	for i, tc := range cases {
		resp[i] = toTestCaseResponse(tc)
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *CodingHandler) CreateTestCase(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusBadRequest, "invalid question id")
		return
	}
	_, err = h.queries.GetCodingQuestion(r.Context(), id, tileID)
	if err != nil {
		writeError(w, http.StatusNotFound, "question not found")
		return
	}
	var req struct {
		Input          string `json:"input"`
		ExpectedOutput string `json:"expectedOutput"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	tc, err := h.queries.CreateTestCase(r.Context(), id, req.Input, req.ExpectedOutput)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create test case")
		return
	}
	writeJSON(w, http.StatusCreated, toTestCaseResponse(tc))
}

func (h *CodingHandler) DeleteTestCase(w http.ResponseWriter, r *http.Request) {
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
	questionID, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid question id")
		return
	}
	_, err = h.queries.GetCodingQuestion(r.Context(), questionID, tileID)
	if err != nil {
		writeError(w, http.StatusNotFound, "question not found")
		return
	}
	tcIDStr := chi.URLParam(r, "tcId")
	tcID, err := uuid.Parse(tcIDStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid test case id")
		return
	}
	if err := h.queries.DeleteTestCase(r.Context(), tcID, questionID); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeError(w, http.StatusNotFound, "test case not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete test case")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
