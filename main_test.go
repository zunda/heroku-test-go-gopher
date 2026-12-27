package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"
)

func TestInterruptedPost(t *testing.T) {
	handler := newHandler()
	body := io.MultiReader(strings.NewReader("partial"), iotest.ErrReader(io.ErrUnexpectedEOF))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/", body))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("interrupted POST returned %d, want 503", w.Code)
	}

	w = httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader("hello")))
	if w.Code != http.StatusOK || w.Body.String() != "Request body was 5 bytes\n" {
		t.Fatalf("subsequent POST returned %d, %q", w.Code, w.Body.String())
	}
}
