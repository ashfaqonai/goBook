package httpexample

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"chapter03/examples/domain"
)

func TestUsersHTTP(t *testing.T) {
	router := NewUserRouter(&domain.MockUserStore{})
	server := httptest.NewServer(router)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/v1/users/1")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d", resp.StatusCode)
	}

	var user domain.User
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		t.Fatal(err)
	}
	if user.ID != 1 || user.Email != "test@example.com" {
		t.Fatalf("unexpected user: %+v", user)
	}
}
