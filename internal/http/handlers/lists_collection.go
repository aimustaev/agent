package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"listsapi/internal/service"
)

type createListRequest struct {
	Title string `json:"title"`
}

func (h *ListsHandler) CreateList(w http.ResponseWriter, r *http.Request) {
	var req createListRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "invalid JSON")
		return
	}
	item, err := h.Svc.Create(req.Title)
	if err != nil {
		if service.IsValidation(err) {
			writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "unexpected error")
		return
	}
	writeJSONWithStatus(w, http.StatusCreated, item)
}

func (h *ListsHandler) ListLists(w http.ResponseWriter, r *http.Request) {
	limit, offset, ok := parsePagination(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "VALIDATION_FAILED", "invalid pagination")
		return
	}
	items, total, err := h.Svc.List(limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "unexpected error")
		return
	}
	w.Header().Set("X-Total-Count", strconv.Itoa(total))
	writeJSON(w, http.StatusOK, items)
}
