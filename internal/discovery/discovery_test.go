package discovery

import (
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDiscoverMarkers(t *testing.T) {
	root := t.TempDir()
	backend := filepath.Join(root, "backend")
	frontend := filepath.Join(root, "frontend")
	for _, dir := range []string{backend, frontend} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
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

func TestDiscoverNestedAndIgnoredDirectories(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "services", "worker")
	ignored := filepath.Join(root, "node_modules", "dependency")
	containers := filepath.Join(root, "containers")
	for _, dir := range []string{nested, ignored, containers} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(nested, "pyproject.toml"), []byte("[project]\nname='worker'\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ignored, "package.json"), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(containers, "Dockerfile"), []byte("FROM scratch\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	projects, err := Discover(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 2 {
		t.Fatalf("got %d projects, want 2: %#v", len(projects), projects)
	}
	if projects[0].Path != "containers" || projects[0].Type != "container" {
		t.Fatalf("first project = %#v", projects[0])
	}
	if projects[1].Path != "services/worker" || projects[1].Type != "python" {
		t.Fatalf("second project = %#v", projects[1])
	}
}

func TestDiscoverIsDeterministic(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"zeta", "alpha", "middle"} {
		dir := filepath.Join(root, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte("{}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	first, err := Discover(root)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Discover(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != len(second) {
		t.Fatalf("project counts differ: %d != %d", len(first), len(second))
	}
	for i := range first {
		if first[i] != second[i] {
			t.Fatalf("discovery differs at %d: %#v != %#v", i, first[i], second[i])
		}
	}
}

func TestDiscoverMissingAndFileRoots(t *testing.T) {
	_, err := Discover(filepath.Join(t.TempDir(), "missing"))
	if err == nil || !strings.Contains(err.Error(), "resolve discovery root") {
		t.Fatalf("got error %v, want missing-root error", err)
	}
	path := filepath.Join(t.TempDir(), "workspace")
	if err := os.WriteFile(path, []byte("not a directory"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = Discover(path)
	if err == nil || !strings.Contains(err.Error(), "not a directory") {
		t.Fatalf("got error %v, want file-root error", err)
	}
}

func TestDiscoverDoesNotFollowDirectorySymlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symbolic-link setup differs on Windows")
	}
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "go.mod"), []byte("module outside\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "external")); err != nil {
		t.Fatal(err)
	}
	projects, err := Discover(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 0 {
		t.Fatalf("discovery followed a directory symlink: %#v", projects)
	}
}

func TestDiscoverPermissionError(t *testing.T) {
	current, currentErr := user.Current()
	if runtime.GOOS == "windows" || (currentErr == nil && current.Uid == "0") {
		t.Skip("directory permission checks require a non-root POSIX process")
	}
	root := t.TempDir()
	blocked := filepath.Join(root, "blocked")
	if err := os.Mkdir(blocked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(blocked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(blocked, 0o755) })
	_, err := Discover(root)
	if err == nil {
		t.Fatal("expected inaccessible directory error")
	}
}
