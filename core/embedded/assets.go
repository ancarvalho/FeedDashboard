package embedded

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/rs/zerolog/log"
)

type EmbeddedAssets struct {
	assets map[string]string
}

//go:embed all:static
var embeddedAssets embed.FS

var embeddedFS fs.FS

func InitAssets() EmbeddedAssets {
	assetsManifest := make(map[string]string)
	subFs, err := fs.Sub(embeddedAssets, "static")
	if err != nil {
		log.Fatal().Msg("Failed to Create assets Directory")
	}

	embeddedFS = subFs

	file, err := embeddedFS.Open("asset-manifest.json")
	if err != nil {
		log.Panic().Err(err).Msg("Failed to Open Manifest")
	}
	defer file.Close()

	if err := json.NewDecoder(file).Decode(&assetsManifest); err != nil {
		log.Panic().Err(err).Msg("Failed To Decode Assets Manifest")
	}

	log.Debug().Msgf("Loaded %d Assets from manifest", len(assetsManifest))
	return EmbeddedAssets{assets: assetsManifest}
}

func (e *EmbeddedAssets) GetHashedPath(originalPath string) string {
	key := filepath.ToSlash(originalPath)
	if hashedPath, ok := e.assets[key]; ok {
		return hashedPath
	}
	log.Debug().Msgf("Failed to retrieve hashed path for %s, falling back to original", originalPath)
	return originalPath
}

func AssetsHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}

		path := r.URL.Path
		if strings.Contains("..", path) {
			http.Error(w, "Invalid Path", http.StatusBadRequest)
		}

		var file fs.File
		var info fs.FileInfo
		var err error

		if acceptsGzip := strings.Contains(r.Header.Get("Accept-Encoding"), "gzip"); acceptsGzip {
			if file, err = embeddedFS.Open(path + ".gz"); err == nil {
				defer file.Close()
				if info, err = file.Stat(); err == nil {
					w.Header().Set("Content-Encoding", "gzip")
					w.Header().Set("Vary", "Accept-Encoding")
				}
			}
		}

		if file == nil {
			if file, err = embeddedFS.Open(path); err != nil {
				http.NotFound(w, r)
				return
			}
			defer file.Close()
			if info, err = file.Stat(); err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
		}

		etag := fmt.Sprintf(`W/"%s"`, filepath.Base(path))
		w.Header().Set("ETag", etag)
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")

		contentType := guessContentType(path)
		if contentType == "" {
			contentType = "application/octet-stream"
		}
		w.Header().Set("Content-Type", contentType)

		http.ServeContent(w, r, info.Name(), info.ModTime(), file.(io.ReadSeeker))
	})
}

func guessContentType(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".css":
		return "text/css; charset=utf-8"
	case ".js":
		return "application/javascript; charset=utf-8"
	case ".html":
		return "text/html; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".json":
		return "application/json"
	case ".xml":
		return "application/xml; charset=utf-8"
	case ".txt":
		return "text/plain; charset=utf-8"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".ico":
		return "image/x-icon"
	case ".woff2":
		return "font/woff2"
	case ".woff":
		return "font/woff"
	case ".ttf":
		return "font/ttf"
	default:
		return "application/octet-stream"
	}
}
