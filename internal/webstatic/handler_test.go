package webstatic

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestSPAHandlerServingAndFallbacks(t *testing.T) {
	memFS := fstest.MapFS{
		"web/dist/experience/index.html":    &fstest.MapFile{Data: []byte("<html>experience</html>")},
		"web/dist/experience/assets/app.js": &fstest.MapFile{Data: []byte("console.log('ok')")},
	}

	h := NewSPAHandler(memFS, "", "experience")

	// 1. Fingerprinted static assets should be served with an immutable Cache-Control header
	assetReq := httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)
	assetRec := httptest.NewRecorder()
	h.ServeHTTP(assetRec, assetReq)
	if assetRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for asset, got %d", assetRec.Code)
	}
	if !strings.Contains(assetRec.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("expected immutable Cache-Control, got %q", assetRec.Header().Get("Cache-Control"))
	}

	// 2. SPA routes should fall back to index.html with no-cache
	spaReq := httptest.NewRequest(http.MethodGet, "/sign-in?authRequestId=abc", nil)
	spaRec := httptest.NewRecorder()
	h.ServeHTTP(spaRec, spaReq)
	if spaRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for SPA route, got %d", spaRec.Code)
	}
	if spaRec.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("expected no-cache for index.html, got %q", spaRec.Header().Get("Cache-Control"))
	}
	body, _ := io.ReadAll(spaRec.Body)
	if !strings.Contains(string(body), "experience") {
		t.Fatalf("expected index.html body, got %q", string(body))
	}

	// 3. Unmatched reserved backend prefixes must never fall back to HTML
	for _, reserved := range []string{"/api/unknown", "/oidc/unknown", "/callback/none", "/interaction/none"} {
		req := httptest.NewRequest(http.MethodGet, reserved, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 for %s, got %d", reserved, rec.Code)
		}
	}

	// 4. Unbuilt frontend returns 503
	emptyHandler := NewSPAHandler(fstest.MapFS{}, "", "console")
	missReq := httptest.NewRequest(http.MethodGet, "/", nil)
	missRec := httptest.NewRecorder()
	emptyHandler.ServeHTTP(missRec, missReq)
	if missRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when index.html missing, got %d", missRec.Code)
	}
}
