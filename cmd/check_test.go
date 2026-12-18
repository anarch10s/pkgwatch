package cmd

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCheckKeepsResultsWhenOneUpstreamFails(t *testing.T) {
	root := t.TempDir()
	write := func(name string) string {
		t.Helper()
		path := filepath.Join(root, name)
		source := "pkgname=" + name + "\npkgver=1.0.0\nsource=('https://github.com/example/" + name + "')\n"
		if err := os.WriteFile(path, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	bad, good := write("failed"), write("working")
	want := errors.New("upstream unavailable")
	results, err := check([]string{bad, good}, func(sources []string) (string, error) {
		if len(sources) != 1 {
			t.Fatalf("sources: %q", sources)
		}
		if sources[0] == "https://github.com/example/failed" {
			return "", want
		}
		return "2.0.0", nil
	})
	if !errors.Is(err, want) {
		t.Fatalf("error = %v", err)
	}
	if len(results) != 1 || results[0].Package != "working" || results[0].Latest != "2.0.0" {
		t.Fatalf("results = %#v", results)
	}
}
