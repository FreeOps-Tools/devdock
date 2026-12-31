package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadRejectsUnknownField(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "devdock.yaml")
	data := []byte("version: \"1\"\nworkspace:\n  name: test\n  unknown: true\n")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "field unknown not found") {
		t.Fatalf("got error %v, want unknown-field error", err)
	}
}

func TestResolveWorkspacePathRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	_, err := ResolveWorkspacePath(root, "../outside")
	if err == nil {
		t.Fatal("expected traversal to be rejected")
	}
}
