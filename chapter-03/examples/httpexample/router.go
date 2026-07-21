package httpexample

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"chapter03/examples/domain"
)

// NewUserRouter builds the router used in the chapter's httptest example.
func NewUserRouter(store domain.UserStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/users/", func(w http.ResponseWriter, r *http.Request) {
		idStr := strings.TrimPrefix(r.URL.Path, "/api/v1/users/")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "bad id", http.StatusBadRequest)
			return
		}
		user, err := store.GetByID(r.Context(), id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(user)
	})
	return mux
}
