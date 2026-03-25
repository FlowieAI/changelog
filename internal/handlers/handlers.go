package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/FlowieAI/changelog/internal/models"
	"github.com/FlowieAI/changelog/internal/repository"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// Handler handles HTTP requests
type Handler struct {
	repo repository.Repository
}

// NewHandler creates a new handler
func NewHandler(repo repository.Repository) *Handler {
	return &Handler{repo: repo}
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// SuccessResponse represents a success response
type SuccessResponse struct {
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// PaginatedResponse represents a paginated response
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Total      int         `json:"total"`
	Limit      int         `json:"limit"`
	Offset     int         `json:"offset"`
	TotalPages int         `json:"total_pages"`
}

// respondJSON sends a JSON response
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// respondError sends an error JSON response
func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, ErrorResponse{Error: message})
}

// CreateChangelog handles POST /changelogs
func (h *Handler) CreateChangelog(w http.ResponseWriter, r *http.Request) {
	var req models.CreateChangelogRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := req.Validate(); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	changelog := &models.Changelog{
		ID:          uuid.New(),
		Title:       req.Title,
		Description: req.Description,
		Images:      req.Images,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := h.repo.CreateChangelog(r.Context(), changelog); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to create changelog")
		return
	}

	respondJSON(w, http.StatusCreated, changelog)
}

// GetChangelog handles GET /changelogs/{id}
func (h *Handler) GetChangelog(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid changelog ID")
		return
	}

	changelog, err := h.repo.GetChangelog(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusNotFound, "Changelog not found")
		return
	}

	respondJSON(w, http.StatusOK, changelog)
}

// ListChangelogs handles GET /changelogs
func (h *Handler) ListChangelogs(w http.ResponseWriter, r *http.Request) {
	limit := 10
	offset := 0

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	changelogs, err := h.repo.ListChangelogs(r.Context(), limit, offset)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to fetch changelogs")
		return
	}

	total, err := h.repo.CountChangelogs(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to count changelogs")
		return
	}

	totalPages := (total + limit - 1) / limit

	response := PaginatedResponse{
		Data:       changelogs,
		Total:      total,
		Limit:      limit,
		Offset:     offset,
		TotalPages: totalPages,
	}

	respondJSON(w, http.StatusOK, response)
}

// UpdateChangelog handles PUT /changelogs/{id}
func (h *Handler) UpdateChangelog(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid changelog ID")
		return
	}

	// Get existing changelog
	existing, err := h.repo.GetChangelog(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusNotFound, "Changelog not found")
		return
	}

	var req models.UpdateChangelogRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := req.Validate(); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Update fields if provided
	if req.Title != nil {
		existing.Title = *req.Title
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}
	if req.Images != nil {
		existing.Images = req.Images
	}
	existing.UpdatedAt = time.Now()

	if err := h.repo.UpdateChangelog(r.Context(), existing); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to update changelog")
		return
	}

	respondJSON(w, http.StatusOK, existing)
}

// DeleteChangelog handles DELETE /changelogs/{id}
func (h *Handler) DeleteChangelog(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid changelog ID")
		return
	}

	if err := h.repo.DeleteChangelog(r.Context(), id); err != nil {
		respondError(w, http.StatusNotFound, "Changelog not found")
		return
	}

	respondJSON(w, http.StatusOK, SuccessResponse{Message: "Changelog deleted successfully"})
}

// MarkAsSeen handles POST /changelogs/{id}/seen
func (h *Handler) MarkAsSeen(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	changelogID, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid changelog ID")
		return
	}

	var req models.MarkSeenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := req.Validate(); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	userUUID, err := uuid.Parse(req.UserUUID)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid user UUID")
		return
	}

	// Check if changelog exists
	if _, err := h.repo.GetChangelog(r.Context(), changelogID); err != nil {
		respondError(w, http.StatusNotFound, "Changelog not found")
		return
	}

	if err := h.repo.MarkAsSeen(r.Context(), changelogID, userUUID); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to mark as seen")
		return
	}

	respondJSON(w, http.StatusOK, SuccessResponse{Message: "Marked as seen"})
}

// GetSeenBy handles GET /changelogs/{id}/seen
func (h *Handler) GetSeenBy(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	changelogID, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid changelog ID")
		return
	}

	// Check if changelog exists
	if _, err := h.repo.GetChangelog(r.Context(), changelogID); err != nil {
		respondError(w, http.StatusNotFound, "Changelog not found")
		return
	}

	seenRecords, err := h.repo.GetSeenBy(r.Context(), changelogID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to fetch seen records")
		return
	}

	respondJSON(w, http.StatusOK, seenRecords)
}
