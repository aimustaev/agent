package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"listsapi/internal/http/handlers"
	"listsapi/internal/http/middleware"
	"listsapi/internal/service"
)

func NewRouter(svc *service.ListService) http.Handler {
	h := &handlers.ListsHandler{Svc: svc}

	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler { return middleware.RequestID(next) })

	r.Get("/health", h.Health)
	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/lists", func(r chi.Router) {
			r.Get("/", h.ListLists)
			r.Post("/", h.CreateList)
			r.Get("/{id}", h.GetList)
			r.Patch("/{id}", h.UpdateList)
			r.Delete("/{id}", h.DeleteList)
		})
	})

	return r
}
