package config

import (
	"os"
	"path/filepath"
	"runtime"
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

func TestLoadRejectsDuplicateYAMLKey(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "devdock.yaml")
	if err := os.WriteFile(path, []byte("version: \"1\"\nworkspace:\n  name: test\n  name: duplicate\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "mapping key \"name\" already defined") {
		t.Fatalf("got error %v, want duplicate-key error", err)
	}
}

func TestLoadRejectsMultipleYAMLDocuments(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "devdock.yaml")
	data := []byte("version: \"1\"\nworkspace:\n  name: test\n---\nversion: \"1\"\n")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "multiple YAML documents") {
		t.Fatalf("got error %v, want multiple-document error", err)
	}
}

func TestResolveWorkspacePathRejectsAbsolutePath(t *testing.T) {
	root := t.TempDir()
	_, err := ResolveWorkspacePath(root, filepath.Join(root, "backend"))
	if err == nil {
		t.Fatal("expected absolute project path to be rejected")
	}
}

func TestResolveWorkspacePathRejectsSymlinkEscape(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symbolic-link setup differs on Windows")
	}
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "backend")); err != nil {
		t.Fatal(err)
	}
	_, err := ResolveWorkspacePath(root, "backend")
	if err == nil || !strings.Contains(err.Error(), "outside") {
		t.Fatalf("got error %v, want symlink escape error", err)
	}
}

func TestSaveRefusesToOverwriteExistingFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "devdock.yaml")
	if err := os.WriteFile(path, []byte("original\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := Save(path, Default("test", nil))
	if err == nil || !strings.Contains(err.Error(), "refusing to overwrite") {
		t.Fatalf("got error %v, want existing-file refusal", err)
	}
	content, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(content) != "original\n" {
		t.Fatalf("existing file changed: %q", content)
	}
}

func TestValidateRejectsDuplicateServiceAndCycle(t *testing.T) {
	root := t.TempDir()
	cfg := Config{
		Version:   "1",
		Workspace: Workspace{Name: "test"},
		Services: []Service{
			{Name: "api", DependsOn: []string{"worker"}},
			{Name: "worker", DependsOn: []string{"api"}},
			{Name: "api"},
		},
	}
	err := Validate(cfg, root)
	if err == nil || !strings.Contains(err.Error(), "duplicate service name") {
		t.Fatalf("got error %v, want duplicate-service error", err)
	}
	cfg.Services = cfg.Services[:2]
	err = Validate(cfg, root)
	if err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("got error %v, want dependency-cycle error", err)
	}
}
