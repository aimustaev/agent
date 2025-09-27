package main

import (
	"log"
	"net/http"
	"os"
	"time"

	ihttp "listsapi/internal/http"
	"listsapi/internal/repository/mem"
	"listsapi/internal/service"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	listRepository := mem.NewListRepo()
	listService := service.NewListService(listRepository)
	router := ihttp.NewRouter(listService)

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("server listening on http://localhost:%s", port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
