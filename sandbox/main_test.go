package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// Every example the docs embed must render as a whole Iridium page.
// SANDBOX_DUMP=dir also writes each page there, for a look at the markup.
func TestExamplesRender(t *testing.T) {
	h := newHandler()
	dump := os.Getenv("SANDBOX_DUMP")
	for _, e := range examples.All() {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/sandbox/"+e.Slug, nil))
		body := rec.Body.String()
		if rec.Code != 200 || !strings.Contains(body, "</html>") || !strings.Contains(body, "<form") {
			t.Errorf("%s: status %d, %d bytes, want a whole page with a form", e.Slug, rec.Code, len(body))
		}
		if dump != "" {
			_ = os.WriteFile(filepath.Join(dump, e.Slug+".html"), []byte(body), 0o644)
		}
	}
}
