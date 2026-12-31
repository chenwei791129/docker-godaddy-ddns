package godaddy

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

const path = "/v3/domains/zones/example.com/dns-records"
const item = `{"recordId":"rec_a1","name":"@","type":"A","data":"192.0.2.1","ttl":3600}`

func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test" || r.Header.Get("Accept") != "application/json" {
			t.Error("missing bearer token or JSON accept header")
		}
		handler(w, r)
	}))
	t.Cleanup(srv.Close)
	return &Client{BaseURL: srv.URL, PAT: "test"}
}

func TestLookup(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		want       *Record
		bad        bool
	}{
		{"apex", `{"items":[` + item + `],"links":[]}`, &Record{ID: "rec_a1", Name: "@", Type: "A", Data: "192.0.2.1", TTL: 3600}, false},
		{"missing", `{"items":[],"links":[]}`, nil, false},
		{"multiple", `{"items":[` + item + "," + item + `],"links":[]}`, nil, true},
		{"more pages", `{"items":[` + item + `],"links":[{"rel":"next","href":"https://example.com/page2"}]}`, nil, true},
		{"missing ID", `{"items":[{"name":"@","type":"A","data":"192.0.2.1","ttl":600}],"links":[]}`, nil, true},
		{"wrong host", `{"items":[{"recordId":"rec","name":"www","type":"A","data":"192.0.2.1","ttl":600}],"links":[]}`, nil, true},
		{"missing links", `{"items":[]}`, nil, true},
		{"missing items", `{"links":[]}`, nil, true},
		{"null", `null`, nil, true},
		{"empty", "", nil, true},
		{"invalid", "{", nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != path || r.URL.Query().Encode() != "name=%40&pageSize=2&type=A" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL)
				}
				_, _ = io.WriteString(w, tc.body)
			})
			got, err := c.Lookup(t.Context(), "example.com", "A", "@")
			if (err != nil) != tc.bad || (got == nil) != (tc.want == nil) || got != nil && *got != *tc.want {
				t.Errorf("got %+v, err %v", got, err)
			}
		})
	}
}

func TestSave(t *testing.T) {
	for _, tc := range []struct {
		method, id, suffix string
		status             int
	}{
		{"POST", "", "", 201}, {"PUT", "rec/a?", "/rec%2Fa%3F", 200},
	} {
		t.Run(tc.method, func(t *testing.T) {
			c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				if r.Method != tc.method || r.URL.EscapedPath() != path+tc.suffix {
					t.Errorf("unexpected request %s %s", r.Method, r.URL)
				}
				if r.Header.Get("Content-Type") != "application/json" || string(body) != `{"name":"@","type":"A","data":"192.0.2.1","ttl":3600}` {
					t.Errorf("unexpected content type %q or body %s", r.Header.Get("Content-Type"), body)
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, item)
			})
			if err := c.Save(t.Context(), "example.com", Record{ID: tc.id, Name: "@", Type: "A", Data: "192.0.2.1", TTL: 3600}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestAPIError(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(403)
		_, _ = io.WriteString(w, `{"name":"ACCESS_DENIED","correlationId":"abc","message":"Authenticated user is not allowed access","details":[]}`)
	})
	_, err := c.Lookup(context.Background(), "example.com", "A", "@")
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want *APIError", err)
	}
	if apiErr.StatusCode != http.StatusForbidden || apiErr.Code != "ACCESS_DENIED" {
		t.Errorf("APIError = %+v", apiErr)
	}
	want := "GoDaddy API returned HTTP 403: ACCESS_DENIED: Authenticated user is not allowed access"
	if err.Error() != want {
		t.Errorf("Error() = %q, want %q", err.Error(), want)
	}
}

func TestAPIErrorWithoutJSONBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream unavailable", http.StatusBadGateway)
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, PAT: "test"}
	err := c.Save(t.Context(), "example.com", Record{Data: "198.51.100.4"})
	if err == nil || err.Error() != "GoDaddy API returned HTTP 502" {
		t.Errorf("error = %v", err)
	}
}

func TestMissingCredential(t *testing.T) {
	c := &Client{BaseURL: "http://127.0.0.1:1"}
	if _, err := c.Lookup(context.Background(), "example.com", "A", "@"); err == nil {
		t.Error("expected an error without a credential")
	}
}

func TestAPIErrorFormats(t *testing.T) {
	tests := []struct {
		err  APIError
		want string
	}{
		{APIError{StatusCode: 401, Code: "UNABLE_TO_AUTHENTICATE", Message: "Unauthorized"}, "GoDaddy API returned HTTP 401: UNABLE_TO_AUTHENTICATE: Unauthorized"},
		{APIError{StatusCode: 401, Message: "Unauthorized"}, "GoDaddy API returned HTTP 401: Unauthorized"},
		{APIError{StatusCode: 401, Code: "UNABLE_TO_AUTHENTICATE"}, "GoDaddy API returned HTTP 401: UNABLE_TO_AUTHENTICATE"},
		{APIError{StatusCode: 500}, "GoDaddy API returned HTTP 500"},
	}
	for _, tt := range tests {
		if got := tt.err.Error(); got != tt.want {
			t.Errorf("Error() = %q, want %q", got, tt.want)
		}
	}
}
