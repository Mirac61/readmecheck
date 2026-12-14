package github

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLocalTree(t *testing.T) {
	root := t.TempDir()
	for _, f := range []string{"README.md", "docs/media/a.png", ".git/config", "node_modules/x/y.js"} {
		p := filepath.Join(root, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := LocalTree(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"README.md", "docs", "docs/media", "docs/media/a.png"} {
		if !got[want] {
			t.Errorf("missing %q in %v", want, got)
		}
	}
	for _, skip := range []string{".git", ".git/config", "node_modules", "node_modules/x/y.js"} {
		if got[skip] {
			t.Errorf("%q should be skipped", skip)
		}
	}
}
