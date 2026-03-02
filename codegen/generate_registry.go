//go:build ignore

package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	log.Println("Generating widget registry (widgets/all/all.go)...")

	widgetsDir := "widgets"
	entries, err := os.ReadDir(widgetsDir)
	if err != nil {
		log.Fatalf("Failed to read widgets directory: %v", err)
	}

	var imports []string
	for _, entry := range entries {
		if entry.IsDir() && entry.Name() != "all" {
			// Check if it's a valid widget (has a go.mod)
			if _, err := os.Stat(filepath.Join(widgetsDir, entry.Name(), "go.mod")); err == nil {
				imports = append(imports, fmt.Sprintf("\t_ \"github.com/ancarvalho/widgets/%s\"", entry.Name()))
			}
		}
	}
	// Always include zonelayout
	// imports = append(imports, "\t_ \"github.com/ancarvalho/widgets/zonelayout\"")

	// Build the file content using a raw string literal for the template
	content := "package all\n\nimport (\n" + strings.Join(imports, "\n") + "\n)\n"

	outputPath := filepath.Join(widgetsDir, "all", "all.go")
	if err := os.WriteFile(outputPath, []byte(content), 0644); err != nil {
		log.Fatalf("Failed to write registry file: %v", err)
	}

	log.Printf("Successfully registered %d widgets in %s\n", len(imports), outputPath)
}
