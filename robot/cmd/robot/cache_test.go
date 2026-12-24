package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPilotFilesAreRevalidated(t *testing.T) {
	w := httptest.NewRecorder()
	revalidate(http.NotFoundHandler()).ServeHTTP(w, httptest.NewRequest("GET", "/css/style.css", nil))
	if got := w.Header().Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("Cache-Control = %q", got)
	}
}
