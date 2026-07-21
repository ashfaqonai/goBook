package handlers

import (
	"encoding/json"
	"net/http"

	"small-app/internal/services"
)

func GetUsers(
	w http.ResponseWriter,
	r *http.Request,
) {
	users := services.FetchUsers()

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	_ = json.NewEncoder(w).Encode(users)
}
