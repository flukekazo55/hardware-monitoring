package webui

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

const placeholderIndexMessage = "Frontend assets have not been built yet."

// embeddedAssets contains the built Angular application.
//
//go:embed static
var embeddedAssets embed.FS

// NewHandler creates a static file handler with SPA fallback support.
func NewHandler() (http.Handler, error) {
	assets, err := fs.Sub(embeddedAssets, "static")
	if err != nil {
		return nil, fmt.Errorf("load embedded assets: %w", err)
	}

	serveFS, err := selectAssetRoot(assets)
	if err != nil {
		return nil, err
	}

	indexHTML, err := fs.ReadFile(serveFS, "index.html")
	if err != nil {
		return nil, fmt.Errorf("read embedded index: %w", err)
	}

	fileServer := http.FileServer(http.FS(serveFS))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cleanPath := path.Clean(strings.TrimPrefix(r.URL.Path, "/"))
		if cleanPath == "." || cleanPath == "/" || !strings.Contains(path.Base(cleanPath), ".") {
			serveIndex(indexHTML, w, r)
			return
		}

		fileServer.ServeHTTP(w, r)
	}), nil
}

func selectAssetRoot(assets fs.FS) (fs.FS, error) {
	rootIndex, err := fs.ReadFile(assets, "index.html")
	if err == nil && !strings.Contains(string(rootIndex), placeholderIndexMessage) {
		return assets, nil
	}

	browserFS, browserErr := fs.Sub(assets, "browser")
	if browserErr == nil {
		browserIndex, err := fs.ReadFile(browserFS, "index.html")
		if err == nil && len(browserIndex) > 0 {
			return browserFS, nil
		}
	}

	if err == nil && len(rootIndex) > 0 {
		return assets, nil
	}

	if browserErr != nil {
		return nil, fmt.Errorf("no embedded frontend index found: %w", browserErr)
	}

	return nil, fmt.Errorf("no embedded frontend index found")
}

func serveIndex(indexHTML []byte, w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return
	}

	_, _ = w.Write(indexHTML)
}
