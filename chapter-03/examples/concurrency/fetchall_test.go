package concurrency

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFetchAll(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	urls := []string{server.URL + "/a", server.URL + "/b", server.URL + "/c"}
	out, err := FetchAll(ctx, urls)
	if err != nil {
		t.Fatalf("FetchAll: %v", err)
	}
	if len(out) != 3 {
		t.Fatalf("got %d responses, want 3", len(out))
	}
}

func TestRunWorkerPool(t *testing.T) {
	ctx := context.Background()
	jobs := []Job{
		{ID: 1, Payload: "a"},
		{ID: 2, Payload: "b"},
		{ID: 3, Payload: "c"},
	}
	results := RunWorkerPool(ctx, 2, jobs)
	if len(results) != 3 {
		t.Fatalf("got %d results, want 3", len(results))
	}
}

func TestIntegerRange(t *testing.T) {
	sum := 0
	for i := range 10 {
		sum += i
	}
	if sum != 45 {
		t.Fatalf("sum=%d want 45", sum)
	}
}
