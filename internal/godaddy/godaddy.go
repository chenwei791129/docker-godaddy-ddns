// Package godaddy is a minimal client for the GoDaddy Domains API v3 DNS
// record endpoints. It is the only code that knows the API shape, so moving to
// another API version only changes this package.
package godaddy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// DefaultBaseURL is the production GoDaddy API.
const DefaultBaseURL = "https://api.godaddy.com"

// Record describes a single DNS record. ID is assigned by GoDaddy.
type Record struct {
	ID   string `json:"recordId,omitempty"`
	Name string `json:"name"`
	Type string `json:"type"`
	Data string `json:"data"`
	TTL  int    `json:"ttl"`
}

// APIError is a non-2xx response from the GoDaddy API.
type APIError struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *APIError) Error() string {
	msg := fmt.Sprintf("GoDaddy API returned HTTP %d", e.StatusCode)
	for _, detail := range []string{e.Code, e.Message} {
		if detail != "" {
			msg += ": " + detail
		}
	}
	return msg
}

// Client calls the GoDaddy DNS record endpoints.
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	PAT        string
}

func recordsPath(zone string) string {
	return "/v3/domains/zones/" + url.PathEscape(zone) + "/dns-records"
}

// Lookup returns nil only for a confirmed empty result. Two matches are
// enough to rule out a safe single-record update.
func (c *Client) Lookup(ctx context.Context, zone, typ, name string) (*Record, error) {
	query := url.Values{"type": {typ}, "name": {name}, "pageSize": {"2"}}
	var page struct {
		Items []Record `json:"items"`
		Links []struct {
			Rel  string
			Href string
		} `json:"links"`
	}
	if err := c.do(ctx, http.MethodGet, recordsPath(zone)+"?"+query.Encode(), nil, &page); err != nil {
		return nil, err
	}
	if page.Items == nil || page.Links == nil {
		return nil, errors.New("incomplete DNS record list")
	}
	for _, link := range page.Links {
		if link.Rel == "" || link.Href == "" || link.Rel == "next" {
			return nil, errors.New("cannot confirm a unique record from DNS pagination")
		}
	}
	switch len(page.Items) {
	case 0:
		return nil, nil
	case 1:
		r := page.Items[0]
		matches := strings.EqualFold(r.Name, name) && r.Type == typ
		validID := strings.TrimSpace(r.ID) != "" && r.ID != "." && r.ID != ".."
		if !matches || !validID || r.Data == "" || r.TTL < 600 || r.TTL > 86400 {
			return nil, errors.New("invalid or mismatched DNS record")
		}
		return &r, nil
	default:
		return nil, errors.New("multiple matching DNS records")
	}
}

// Save creates a missing record or replaces a known record by ID.
// The server-assigned recordId belongs only in the path.
func (c *Client) Save(ctx context.Context, zone string, record Record) error {
	method, path := http.MethodPost, recordsPath(zone)
	if record.ID != "" {
		method = http.MethodPut
		path += "/" + url.PathEscape(record.ID)
		record.ID = ""
	}
	body, err := json.Marshal(record)
	if err != nil {
		return err
	}
	return c.do(ctx, method, path, body, nil)
}

func (c *Client) do(ctx context.Context, method, path string, body []byte, out any) error {
	if c.PAT == "" {
		return errors.New("no GoDaddy credential configured")
	}
	baseURL := c.BaseURL
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(baseURL, "/")+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.PAT)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	payload, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		apiErr := &APIError{StatusCode: resp.StatusCode}
		var envelope struct {
			Code    string `json:"name"`
			Message string `json:"message"`
		}
		if json.Unmarshal(payload, &envelope) == nil {
			apiErr.Code, apiErr.Message = envelope.Code, envelope.Message
		}
		return apiErr
	}
	want := http.StatusOK
	if method == http.MethodPost {
		want = http.StatusCreated
	}
	if resp.StatusCode != want {
		return fmt.Errorf("unexpected GoDaddy API status %d", resp.StatusCode)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(payload, out); err != nil {
		return fmt.Errorf("decode GoDaddy API response: %w", err)
	}
	return nil
}
