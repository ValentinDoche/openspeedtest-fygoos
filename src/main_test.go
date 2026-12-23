package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func request(method, target string, body io.Reader) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	handler().ServeHTTP(w, httptest.NewRequest(method, target, body))
	return w
}

func TestDownloadSize(t *testing.T) {
	w := request(http.MethodGet, "/downloading", nil)
	if w.Code != http.StatusOK || w.Body.Len() != 31457280 {
		t.Errorf("got %d with %d bytes, want 200 with 31457280", w.Code, w.Body.Len())
	}
}

func TestUpload(t *testing.T) {
	for _, c := range []struct{ size, want int }{
		{30 << 20, http.StatusOK},
		{35 << 20, http.StatusOK},
		{35<<20 + 1, http.StatusRequestEntityTooLarge},
	} {
		w := request(http.MethodPost, "/upload", bytes.NewReader(make([]byte, c.size)))
		if w.Code != c.want {
			t.Errorf("%d bytes: got %d, want %d", c.size, w.Code, c.want)
		}
	}
}

// The page uploads with Content-Type: application/octet-stream, so a browser
// testing this server from another one (?Host=) sends a preflight first.
func TestPreflightAllowsContentType(t *testing.T) {
	w := request(http.MethodOptions, "/upload", nil)
	if w.Code != http.StatusOK {
		t.Errorf("got %d, want 200", w.Code)
	}
	for name, want := range map[string]string{
		"Access-Control-Allow-Origin":  "*",
		"Access-Control-Allow-Methods": "GET, POST, OPTIONS",
		"Access-Control-Allow-Headers": "Content-Type",
	} {
		if got := w.Header().Get(name); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}

func TestPrefixRedirectKeepsQuery(t *testing.T) {
	for target, want := range map[string]string{
		*prefix:                                 *prefix + "/",
		*prefix + "?Run&Host=http://other:3000": *prefix + "/?Run&Host=http://other:3000",
	} {
		w := request(http.MethodGet, target, nil)
		if got := w.Header().Get("Location"); w.Code != http.StatusMovedPermanently || got != want {
			t.Errorf("%s: got %d to %q, want 301 to %q", target, w.Code, got, want)
		}
	}
}
