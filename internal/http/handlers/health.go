package handlers

import (
	"net/http"
)

func (h *ListsHandler) Health(response http.ResponseWriter, request *http.Request) {
	writeJSON(response, http.StatusOK, map[string]string{"status": "ok"})
}
