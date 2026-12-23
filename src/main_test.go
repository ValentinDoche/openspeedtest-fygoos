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
	} {
		w := request(http.MethodPost, "/upload", bytes.NewReader(make([]byte, c.size)))
		if w.Code != c.want {
			t.Errorf("%d bytes: got %d, want %d", c.size, w.Code, c.want)
		}
	}
}
