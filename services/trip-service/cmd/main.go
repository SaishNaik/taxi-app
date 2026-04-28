package main

import (
	"log"
	"net/http"
	h "ride-sharing/services/trip-service/internal/infrastructure/http"
	"ride-sharing/services/trip-service/internal/infrastructure/repository"
	"ride-sharing/services/trip-service/internal/service"
	"ride-sharing/shared/env"
)

var (
	httpAddr = env.GetString("HTTP_ADDR", ":8083")
)

func main() {

	repo := repository.NewInMemRepo()
	svc := service.NewService(repo)
	handler := h.TripHandler{
		Service: svc,
	}

	// ctx := context.Background()
	// trip,err := svc.Create(ctx,fare)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /preview", handler.Preview)
	server := &http.Server{
		Addr:    httpAddr,
		Handler: mux,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Failed to start server", err)
	}

}
