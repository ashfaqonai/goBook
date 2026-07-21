package concurrency

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Response is the result of a single fetch.
type Response struct {
	URL      string
	Status   int
	BodySize int
}

func fetch(ctx context.Context, url string) (Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Response{}, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Response{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Response{}, err
	}

	return Response{
		URL:      url,
		Status:   resp.StatusCode,
		BodySize: len(body),
	}, nil
}

// FetchAll fetches multiple URLs concurrently (chapter: parallel API calls).
func FetchAll(ctx context.Context, urls []string) ([]Response, error) {
	type result struct {
		resp Response
		err  error
	}
	ch := make(chan result)
	for _, url := range urls {
		go func(u string) {
			r, err := fetch(ctx, u)
			ch <- result{r, err}
		}(url)
	}
	var out []Response
	for range urls {
		res := <-ch
		if res.err != nil {
			return nil, res.err
		}
		out = append(out, res.resp)
	}
	return out, nil
}

// ProcessOrder is a stand-in for the chapter's go processOrder(order) example.
func ProcessOrder(orderID string) {
	fmt.Println("processing order", orderID)
}

// GetUserWithTimeout shows context.WithTimeout used around a repository call.
func GetUserWithTimeout(
	parent context.Context,
	getByID func(context.Context, int) (string, error),
	id int,
) (string, error) {
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()

	user, err := getByID(ctx, id)
	if err != nil {
		return "", fmt.Errorf("get user: %w", err)
	}
	return user, nil
}
