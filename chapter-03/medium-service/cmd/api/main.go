package main

import (
	"log"
	"net/http"

	"medium-service/internal/handlers"
	"medium-service/internal/models"
	"medium-service/internal/repository"
	"medium-service/internal/services"
)

func main() {
	repo := &repository.MemoryProductRepository{
		Products: []models.Product{
			{ID: 1, Name: "Keyboard", Price: 49.99},
			{ID: 2, Name: "Mouse", Price: 19.99},
		},
	}
	svc := services.NewProductService(repo)
	h := handlers.NewProductHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("/products", h.List)

	log.Println("Starting medium-service on :8081")
	if err := http.ListenAndServe(":8081", mux); err != nil {
		log.Fatal(err)
	}
}
