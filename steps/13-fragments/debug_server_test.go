package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDebugServer(t *testing.T) {
	a := &app{store: NewMemoryStore()}
	srv := newServer(a)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?fragment=1", nil)
	srv.ServeHTTP(rec, req)

	body := rec.Body.String()
	t.Logf("Status: %d", rec.Code)
	t.Logf("Contains <html: %v", strings.Contains(body, "<html"))
	t.Logf("Contains hats: %v", strings.Contains(body, "class=\"hats\""))
	t.Logf("Body start: %s", body[:300])
}
