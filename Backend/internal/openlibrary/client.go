package openlibrary

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const searchLimit = 10

type Client struct {
	http *http.Client
}

var (
	ErrBadResponse = errors.New("bad response from Open Library")
)

// trimmed Open Library search result
type Book struct {
	Key               string   `json:"key"` // e.g. "/works/OL45804W"
	Title             string   `json:"title"`
	Authors           []string `json:"author_name,omitempty"`
	FirstPublishYear  int      `json:"first_publish_year,omitempty"`
	CoverID           int      `json:"cover_i,omitempty"`
	EditionCount      int      `json:"edition_count,omitempty"`
	DescriptionString string   `json:"description,omitempty"`
}

func NewClient() *Client {
	return &Client{http: &http.Client{Timeout: 10 * time.Second}}
}

func (client *Client) Search(ctx context.Context, query string) ([]Book, error) {
	searchParams := url.Values{}
	searchParams.Set("q", query)
	searchParams.Set("limit", strconv.Itoa(searchLimit))
	searchParams.Set("fields", "key,title,author_name,first_publish_year,"+
		"cover_i,edition_count")
	searchURL := "https://openlibrary.org/search.json?" + searchParams.Encode()

	var result struct {
		Docs []Book `json:"docs"`
	}
	err := client.getJSON(ctx, searchURL, &result)
	if err != nil {
		return nil, err
	}
	for i := range result.Docs {
		result.Docs[i].DescriptionString, err = client.fetchDescription(ctx, result.Docs[i].Key)
		if err != nil {
			log.Printf("failed to fetch description for %s: %v", result.Docs[i].Key, err)
		}
	}
	return result.Docs, nil
}

// example url: https://openlibrary.org/works/OL45804W.json   example key: /works/OL45804W
func (client *Client) fetchDescription(ctx context.Context, key string) (string, error) {
	if !strings.HasPrefix(key, "/works/OL") || !strings.HasSuffix(key, "W") {
		return "", errors.New("invalid key format")
	}
	getURL := "https://openlibrary.org" + key + ".json"

	var resultJSON struct {
		Description any `json:"description"`
	}
	err := client.getJSON(ctx, getURL, &resultJSON)
	if err != nil {
		return "", err
	}
	switch description := resultJSON.Description.(type) {
	case string:
		return description, nil
	case map[string]any:
		typeString, ok := description["type"].(string)
		if !ok || typeString != "/type/text" {
			return "", errors.New("description object missing type")
		}
		descriptionString, ok := description["value"].(string)
		if !ok || descriptionString == "" {
			return "", errors.New("description object missing value")
		}
		return descriptionString, nil
	default:
		return "", nil
	}
}

func (client *Client) getJSON(ctx context.Context, getURL string, target any) error {

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, getURL, nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", "BookWurms/1.0 (BookWurms@example.org)")

	response, err := client.http.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return ErrBadResponse
	}

	return json.NewDecoder(response.Body).Decode(target)
}
