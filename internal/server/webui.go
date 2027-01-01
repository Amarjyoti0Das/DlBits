package server

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

func resolveWebUIAsset(urlPath string) (string, bool) {
	if urlPath == "/" {
		return "index.html", true
	}
	cleaned := path.Clean(urlPath)
	if !strings.HasPrefix(cleaned, "/") || strings.Contains(cleaned, "..") {
		return "", false
	}
	rel := strings.TrimPrefix(cleaned, "/")
	if rel == "" || rel == "." {
		return "index.html", true
	}
	for _, part := range strings.Split(rel, "/") {
		if part == "" || strings.HasPrefix(part, ".") {
			return "", false
		}
	}
	return rel, true
}

func isWebUIAsset(sub fs.FS, urlPath string) bool {
	if sub == nil {
		return false
	}
	rel, ok := resolveWebUIAsset(urlPath)
	if !ok {
		return false
	}
	info, err := fs.Stat(sub, rel)
	return err == nil && !info.IsDir()
}

func (s *Server) webUIHandler(sub fs.FS) http.Handler {
	if sub == nil {
		return http.NotFoundHandler()
	}
	fileServer := http.FileServer(http.FS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isWebUIAsset(sub, r.URL.Path) {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		fileServer.ServeHTTP(w, r)
	})
}
