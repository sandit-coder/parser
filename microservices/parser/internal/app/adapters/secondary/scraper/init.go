package scraper

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

type HTTPScraper struct {
	name   string
	url    string
	client *http.Client
}

func New(name, url string) *HTTPScraper {
	return &HTTPScraper{
		name:   name,
		url:    url,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

// Fetch makes an HTTP GET to the configured URL.
// The `since` parameter is available for scrapers that support incremental fetching
// (e.g. via query params). Basic HTTP scraper ignores it.
func (s *HTTPScraper) Fetch(ctx context.Context, _ time.Time) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url, nil)
	if err != nil {
		return nil, fmt.Errorf("build request for %s: %w", s.name, err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", s.name, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s returned unexpected status %d", s.name, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body from %s: %w", s.name, err)
	}

	return body, nil
}
