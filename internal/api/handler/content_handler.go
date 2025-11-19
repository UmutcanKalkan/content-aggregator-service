package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"content-aggregator-service/internal/domain"
	"content-aggregator-service/internal/service"

	"github.com/go-chi/chi/v5"
)

type ContentHandler struct {
	contentService *service.ContentService
}

func NewContentHandler(contentService *service.ContentService) *ContentHandler {
	return &ContentHandler{
		contentService: contentService,
	}
}

func (h *ContentHandler) SearchContents(w http.ResponseWriter, r *http.Request) {
	keyword := r.URL.Query().Get("keyword")
	contentType := domain.ContentType(r.URL.Query().Get("type"))
	sortBy := r.URL.Query().Get("sort_by")

	pageStr := r.URL.Query().Get("page")
	pageSizeStr := r.URL.Query().Get("page_size")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 {
		pageSize = 10
	}

	if sortBy == "" {
		sortBy = "relevance"
	}

	req := &domain.SearchRequest{
		Keyword:     keyword,
		ContentType: contentType,
		SortBy:      sortBy,
		Page:        page,
		PageSize:    pageSize,
	}

	response, err := h.contentService.Search(req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Search failed", err)
		return
	}

	respondWithJSON(w, http.StatusOK, response)
}

func (h *ContentHandler) GetContent(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		respondWithError(w, http.StatusBadRequest, "ID required", nil)
		return
	}

	content, err := h.contentService.GetContentByID(id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Content not found", err)
		return
	}

	respondWithJSON(w, http.StatusOK, content)
}

func (h *ContentHandler) SyncProviders(w http.ResponseWriter, r *http.Request) {
	err := h.contentService.SyncProviders()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Sync failed", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{
		"message": "Sync completed successfully",
	})
}

func (h *ContentHandler) ClearContents(w http.ResponseWriter, r *http.Request) {
	err := h.contentService.ClearAllContents()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Clear failed", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{
		"message": "All contents cleared",
	})
}

func (h *ContentHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	respondWithJSON(w, http.StatusOK, map[string]string{
		"status": "healthy",
	})
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "JSON encoding error"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

func respondWithError(w http.ResponseWriter, code int, message string, err error) {
	errResp := ErrorResponse{
		Error: message,
	}
	if err != nil {
		errResp.Message = err.Error()
	}
	respondWithJSON(w, code, errResp)
}
