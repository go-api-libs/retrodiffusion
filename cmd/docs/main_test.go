package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// Each document is kept as it was answered, JSON indented, and where one cannot be had none is written: a half-new
// set of documents would contradict itself.
func TestDownload(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/llms.txt":
			_, _ = w.Write([]byte("# notes\n"))
		case "/openapi.json":
			_, _ = w.Write([]byte(`{"openapi":"3.0.2"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	dir := t.TempDir()

	if err := download(t.Context(), srv.Client(), map[string]string{
		"llms.txt": srv.URL + "/llms.txt", "sub/upstream.json": srv.URL + "/openapi.json",
	}, dir); err != nil {
		t.Fatal(err)
	}

	for path, want := range map[string]string{"llms.txt": "# notes\n", "sub/upstream.json": "{\n  \"openapi\": \"3.0.2\"\n}\n"} {
		got, err := os.ReadFile(filepath.Join(dir, path))
		if err != nil {
			t.Fatal(err)
		}

		if string(got) != want {
			t.Errorf("%s: got %q, want %q", path, got, want)
		}
	}

	empty := t.TempDir()

	if err := download(t.Context(), srv.Client(), map[string]string{
		"llms.txt": srv.URL + "/llms.txt", "gone.md": srv.URL + "/gone.md",
	}, empty); err == nil {
		t.Error("a document that is not there was passed over")
	}

	if left, _ := os.ReadDir(empty); len(left) != 0 {
		t.Errorf("%d files written though one could not be had", len(left))
	}

	if err := download(t.Context(), srv.Client(), map[string]string{"bad.json": srv.URL + "/llms.txt"}, empty); err == nil {
		t.Error("what is no JSON was kept as JSON")
	}
}
