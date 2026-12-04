package openlibrary

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const searchLimit = 20

type Client struct {
	http *http.Client
}

var (
	ErrBadResponse = errors.New("bad response from Open Library")
)

// trimmed Open Library search result
type Book struct {
	Key              string   `json:"key"` // e.g. "/works/OL45804W"
	Title            string   `json:"title"`
	Authors          []string `json:"author_name,omitempty"`
	FirstPublishYear int      `json:"first_publish_year,omitempty"`
	CoverID          int      `json:"cover_i,omitempty"`
	// TODO: remove or add the following fields
	// ISBNs            []string `json:"ia"` // e.g. "isbn_9780340765906", "diuna0000herb"
	// edition_count?
	// series_name?
	// series_position?
}

func NewClient() *Client {
	return &Client{http: &http.Client{Timeout: 10 * time.Second}}
}

func (client *Client) Search(ctx context.Context, query string) ([]Book, error) {
	searchParams := url.Values{}
	searchParams.Set("q", query)
	searchParams.Set("limit", strconv.Itoa(searchLimit))
	searchParams.Set("fields", "key,title,author_name,first_publish_year,cover_i")

	searchURL := "https://openlibrary.org/search.json?" + searchParams.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, searchURL, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "BookWurms/1.0 (BookWurms@example.org)")

	response, err := client.http.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, ErrBadResponse
	}

	var result struct {
		Docs []Book `json:"docs"`
	}
	err = json.NewDecoder(response.Body).Decode(&result)
	if err != nil {
		return nil, err
	}

	return result.Docs, nil
}

// // https://openlibrary.org/dev/docs/api/covers
// func (client *Client) Cover(ctx context.Context, query string) ([]Book, error) {
// 	searchParams := url.Values{}
// 	searchParams.Set("q", query)
// 	searchParams.Set("limit", strconv.Itoa(searchLimit))
// 	searchParams.Set("fields", "key,title,author_name,first_publish_year,cover_i")

// 	searchURL := "https://openlibrary.org/search.json?" + searchParams.Encode()

// 	request, err := http.NewRequestWithContext(ctx, http.MethodGet, searchURL, nil)
// 	if err != nil {
// 		return nil, err
// 	}
// 	request.Header.Set("User-Agent", "BookWurms/1.0 (BookWurms@example.org)")

// 	response, err := client.http.Do(request)
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer response.Body.Close()

// 	if response.StatusCode != http.StatusOK {
// 		return nil, ErrBadResponse
// 	}

// 	var result struct {
// 		Docs []Book `json:"docs"`
// 	}
// 	err = json.NewDecoder(response.Body).Decode(&result)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return result.Docs, nil
// }
