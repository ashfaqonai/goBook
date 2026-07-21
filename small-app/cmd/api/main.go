package main

import (
	"log"
	"net/http"

	"small-app/internal/handlers"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"/users",
		handlers.GetUsers,
	)

	log.Println(
		"Starting server on :8080",
	)

	err := http.ListenAndServe(
		":8080",
		mux,
	)

	if err != nil {
		log.Fatal(err)
	}
}
