//go:build ignore

package main

import (
	"compress/gzip"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	consolidateAndHashAllAssets()
	log.Println("Build script finished successfully!")
}

func consolidateAndHashAllAssets() {
	log.Println("Starting universal asset consolidation, hashing, and manifest generation...")
	embeddedDir := "core/embedded"
	targetBaseDir := filepath.Join(embeddedDir, "static")
	manifest := make(map[string]string)

	if err := os.RemoveAll(targetBaseDir); err != nil {
		log.Fatalf("Failed to clean embedded directory '%s': %v", targetBaseDir, err)
	}
	if err := os.MkdirAll(targetBaseDir, 0755); err != nil {
		log.Fatalf("Failed to create target directory '%s': %v", targetBaseDir, err)
	}
	log.Printf("Cleaned and created target directory: %s", targetBaseDir)

	mainStaticDir := "static"
	err := filepath.WalkDir(mainStaticDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// Skip widgets directory as it's handled separately
		if d.IsDir() || strings.HasPrefix(path, filepath.Join(mainStaticDir, "widgets")) {
			return nil
		}
		relativePath, err := filepath.Rel(mainStaticDir, path)
		if err != nil {
			return err
		}
		hashAndCopy(path, relativePath, targetBaseDir, manifest)
		return nil
	})
	if err != nil {
		log.Fatalf("Error walking main static directory: %v", err)
	}

	widgetsSourceDir := "widgets"
	err = filepath.WalkDir(widgetsSourceDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.Contains(filepath.ToSlash(path), "/static/") {
			parts := strings.Split(filepath.ToSlash(path), "/")
			if len(parts) < 4 {
				return nil
			}
			relativePath := filepath.Join("widgets", parts[1], d.Name())
			hashAndCopy(path, relativePath, targetBaseDir, manifest)
		}
		return nil
	})
	if err != nil {
		log.Fatalf("Error walking widgets directory for assets: %v", err)
	}

	manifestPath := filepath.Join(targetBaseDir, "asset-manifest.json")
	manifestData, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		log.Fatalf("Failed to marshal asset manifest: %v", err)
	}
	if err := os.WriteFile(manifestPath, manifestData, 0644); err != nil {
		log.Fatalf("Failed to write asset manifest: %v", err)
	}
	log.Printf("Universal asset processing complete! Manifest written to %s", manifestPath)
}

func hashAndCopy(sourcePath, manifestKey, targetBaseDir string, manifest map[string]string) {
	hash, err := getFileHash(sourcePath)
	if err != nil {
		log.Fatalf("Failed to hash file %s: %v", sourcePath, err)
	}

	ext := filepath.Ext(manifestKey)
	baseName := strings.TrimSuffix(manifestKey, ext)
	hashedFilename := fmt.Sprintf("%s.%s%s", baseName, hash, ext)

	targetPath := filepath.Join(targetBaseDir, hashedFilename)
	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		log.Fatalf("Failed to create directories for %s: %v", targetPath, err)
	}

	if err := copyFile(sourcePath, targetPath); err != nil {
		log.Fatalf("Failed to copy file from %s to %s: %v", sourcePath, targetPath, err)
	}

	if shouldCompress(sourcePath) {
		if err := gzipFile(sourcePath, targetPath+".gz"); err != nil {
			log.Fatalf("Failed to gzip file for %s: %v", sourcePath, err)
		}
	}
	manifest[filepath.ToSlash(manifestKey)] = filepath.ToSlash(hashedFilename)
}

func gzipFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	gzipWriter := gzip.NewWriter(destFile)
	defer gzipWriter.Close()

	_, err = io.Copy(gzipWriter, sourceFile)
	return err
}

func shouldCompress(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".css", ".js", ".html", ".svg", ".json", ".xml", ".txt", ".jpg", ".jpeg", ".png", ".gif", ".webp", ".ico", ".woff2", ".woff", ".ttf":
		return true
	default:
		return false
	}
}

func getFileHash(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha1.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil))[:8], nil
}

func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()
	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()
	_, err = io.Copy(destFile, sourceFile)
	return err
}
