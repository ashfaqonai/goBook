package main

import (
	"encoding/json"
	"log"
	"net/http"

	contracts "chapter04/go-contracts"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/users/1", func(w http.ResponseWriter, r *http.Request) {
		user := contracts.User{
			ID:    "1",
			Email: "alice@example.com",
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(user)
	})

	log.Println("chapter-04 go-contracts API on :8090")
	if err := http.ListenAndServe(":8090", mux); err != nil {
		log.Fatal(err)
	}
}
