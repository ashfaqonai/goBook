package contracts

import (
	"encoding/json"
	"testing"
)

func TestUserJSONMatchesTypeScriptContract(t *testing.T) {
	user := User{ID: "123", Email: "alice@example.com"}
	b, err := json.Marshal(user)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":"123","email":"alice@example.com"}`
	if string(b) != want {
		t.Fatalf("got %s want %s", b, want)
	}
}
