package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goiridium/iridium-docs/sandbox/examples"
)

// Every example the docs embed must render as a whole Iridium page.
// SANDBOX_DUMP=dir also writes each page there, for a look at the markup.
func TestExamplesRender(t *testing.T) {
	h, err := newHandler()
	if err != nil {
		t.Fatal(err)
	}
	dump := os.Getenv("SANDBOX_DUMP")
	for _, e := range examples.All() {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/sandbox/"+e.Slug, nil))
		body := rec.Body.String()
		if rec.Code != 200 || !strings.Contains(body, "</html>") || !strings.Contains(body, `id="content"`) {
			t.Errorf("%s: status %d, %d bytes, want a whole panel page", e.Slug, rec.Code, len(body))
		}
		if dump != "" {
			_ = os.WriteFile(filepath.Join(dump, e.Slug+".html"), []byte(body), 0o644)
		}
	}
	// Panel examples must open on a whole page of their own panel.
	for _, p := range examples.Panels() {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/sandbox/"+p.ID(), nil))
		body := rec.Body.String()
		if rec.Code != 200 || !strings.Contains(body, "</html>") {
			t.Errorf("panel %s: GET /sandbox/%s: status %d, %d bytes, want a whole page", p.Slug, p.ID(), rec.Code, len(body))
		}
		if dump != "" {
			_ = os.WriteFile(filepath.Join(dump, "p-"+p.Slug+".html"), []byte(body), 0o644)
		}
	}
}
