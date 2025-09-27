package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"listsapi/internal/service"
)

type updateListRequest struct {
	Title string `json:"title"`
}

func (h *ListsHandler) GetList(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/lists/")
	if id == "" || strings.Contains(id, "/") {
		http.NotFound(w, r)
		return
	}
	item, err := h.Svc.Get(id)
	if err != nil {
		if service.IsNotFound(err) {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "list not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "unexpected error")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *ListsHandler) UpdateList(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/lists/")
	if id == "" || strings.Contains(id, "/") {
		http.NotFound(w, r)
		return
	}
	var req updateListRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "invalid JSON")
		return
	}
	item, err := h.Svc.UpdateTitle(id, req.Title)
	if err != nil {
		if service.IsValidation(err) {
			writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
			return
		}
		if service.IsNotFound(err) {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "list not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "unexpected error")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *ListsHandler) DeleteList(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/lists/")
	if id == "" || strings.Contains(id, "/") {
		http.NotFound(w, r)
		return
	}
	if err := h.Svc.Delete(id); err != nil {
		if service.IsNotFound(err) {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "list not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "unexpected error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
