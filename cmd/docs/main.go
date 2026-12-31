// Command docs downloads what Retro Diffusion writes for those who call its API into api/: the notes for agents, the
// guides they point to, and the API's own specification. Run it from the repository's root, as make docs does.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Where the documents are: the examples repository holds the notes for agents and the guides, the website its own
// notes, and the API its specification.
const (
	examples = "https://raw.githubusercontent.com/Retro-Diffusion/api-examples/main/"
	website  = "https://www.retrodiffusion.ai/"
	api      = "https://api.retrodiffusion.ai/"
)

// documents is each file kept, by its path under api/, and where it is downloaded from.
var documents = map[string]string{
	"llms.txt":              examples + "llms.txt",
	"docs/README.md":        examples + "README.md",
	"docs/LOW_POLY.md":      examples + "LOW_POLY.md",
	"docs/ASSISTANT.md":     examples + "ASSISTANT.md",
	"docs/EDIT_TOOLS.md":    examples + "EDIT_TOOLS.md",
	"docs/PIXEL_FIXER.md":   examples + "PIXEL_FIXER.md",
	"docs/V2_MIGRATION.md":  examples + "V2_MIGRATION.md",
	"docs/website.llms.txt": website + "llms.txt",
	"upstream.json":         api + "v2/openapi.json",
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	return download(ctx, http.DefaultClient, documents, "api")
}

// download writes each document under dir, as it is answered: JSON indented, so that a diff shows what changed
// upstream. Nothing is written where one of them cannot be had.
func download(ctx context.Context, cli *http.Client, documents map[string]string, dir string) error {
	got := make(map[string][]byte, len(documents))

	for path, url := range documents {
		body, err := get(ctx, cli, url)
		if err != nil {
			return fmt.Errorf("%s: %w", url, err)
		}

		if filepath.Ext(path) == ".json" {
			indented := &bytes.Buffer{}
			if err := json.Indent(indented, body, "", "  "); err != nil {
				return fmt.Errorf("%s: %w", url, err)
			}

			body = append(indented.Bytes(), '\n')
		}

		got[path] = body
	}

	for path, body := range got {
		path = filepath.Join(dir, path)

		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}

		if err := os.WriteFile(path, body, 0o644); err != nil {
			return err
		}
	}

	return nil
}

// get is what url answers, where it answers 200.
func get(ctx context.Context, cli *http.Client, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	rsp, err := cli.Do(req)
	if err != nil {
		return nil, err
	}
	defer rsp.Body.Close()

	if rsp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("answered %s", rsp.Status)
	}

	return io.ReadAll(rsp.Body)
}
