package discovery

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverMarkers(t *testing.T) {
	root := t.TempDir()
	backend := filepath.Join(root, "backend")
	frontend := filepath.Join(root, "frontend")
	if err := os.MkdirAll(backend, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(frontend, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(backend, "go.mod"), []byte("module example/backend\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(frontend, "package.json"), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	projects, err := Discover(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 2 {
		t.Fatalf("got %d projects, want 2: %#v", len(projects), projects)
	}

	types := map[string]string{}
	for _, project := range projects {
		types[project.Name] = project.Type
	}
	if types["backend"] != "go" {
		t.Fatalf("backend type = %q, want go", types["backend"])
	}
	if types["frontend"] != "node" {
		t.Fatalf("frontend type = %q, want node", types["frontend"])
	}
}
