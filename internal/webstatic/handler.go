// Package webstatic serves the dual frontend SPAs from go:embed (or an optional STATIC_DIR override).
package webstatic

import (
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// NewSPAHandler creates an HTTP handler for a single-page application (SPA):
//   - If staticDir is non-empty, loads assets from <staticDir>/<subDir> on disk (for dev/hot debugging);
//   - Otherwise serves from embeddedFS under web/dist/<subDir>;
//   - Unmatched /api/*, /oidc/*, /callback/*, and /interaction/* requests always return 404 (never fall back to HTML);
//   - Top-level fingerprinted /assets/* files receive long-lived immutable Cache-Control headers, while nested un-hashed files (e.g. /assets/images/*) receive a short cache TTL;
//   - All other frontend routes fall back to index.html with Cache-Control: no-cache.
func NewSPAHandler(embeddedFS fs.FS, staticDir, subDir string) http.Handler {
	var targetFS fs.FS
	var initErr error
	if strings.TrimSpace(staticDir) != "" {
		dir := filepath.Join(strings.TrimSpace(staticDir), subDir)
		targetFS = os.DirFS(dir)
	} else {
		targetFS, initErr = fs.Sub(embeddedFS, path.Join("web/dist", subDir))
	}

	fileServer := http.FileServerFS(targetFS)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if isBackendReservedPrefix(p) {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.NotFound(w, r)
			return
		}
		if initErr != nil {
			http.Error(w, "frontend assets unavailable", http.StatusServiceUnavailable)
			return
		}

		clean := strings.TrimPrefix(path.Clean(p), "/")
		if clean != "" && clean != "." {
			if info, err := fs.Stat(targetFS, clean); err == nil && !info.IsDir() {
				if path.Dir(clean) == "assets" {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				} else if strings.HasPrefix(clean, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=300")
				}
				fileServer.ServeHTTP(w, r)
				return
			}
		}

		indexBytes, err := fs.ReadFile(targetFS, "index.html")
		if err != nil {
			http.Error(w, "frontend bundle not built yet (run npm --prefix web run build)", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodGet {
			_, _ = w.Write(indexBytes)
		}
	})
}

func isBackendReservedPrefix(p string) bool {
	return p == "/api" || strings.HasPrefix(p, "/api/") ||
		p == "/oidc" || strings.HasPrefix(p, "/oidc/") ||
		p == "/callback" || strings.HasPrefix(p, "/callback/") ||
		p == "/interaction" || strings.HasPrefix(p, "/interaction/")
}
