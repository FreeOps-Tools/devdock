package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersionCommand(t *testing.T) {
	cmd, err := newRootCommand()
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	cmd.SetOut(&output)
	cmd.SetArgs([]string{"version"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute version: %v", err)
	}
	if strings.TrimSpace(output.String()) != Version {
		t.Fatalf("got %q, want %q", output.String(), Version)
	}
}

func TestDiscoverJSONIsValid(t *testing.T) {
	root := t.TempDir()
	backend := filepath.Join(root, "backend")
	if err := os.MkdirAll(backend, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(backend, "go.mod"), []byte("module example\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd, err := newRootCommand()
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	var stderr bytes.Buffer
	cmd.SetOut(&output)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"--output", "json", "discover", root})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute discover: %v", err)
	}
	var projects []map[string]string
	if err := json.Unmarshal(output.Bytes(), &projects); err != nil {
		t.Fatalf("stdout is not valid JSON: %v\nstdout=%q\nstderr=%q", err, output.String(), stderr.String())
	}
	if len(projects) != 1 || projects[0]["type"] != "go" {
		t.Fatalf("unexpected JSON: %#v", projects)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr contaminated JSON mode: %q", stderr.String())
	}
}

func TestVersionJSONIsValid(t *testing.T) {
	cmd, err := newRootCommand()
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	cmd.SetOut(&output)
	cmd.SetArgs([]string{"--output", "json", "version"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute version JSON: %v", err)
	}
	var result map[string]string
	if err := json.Unmarshal(output.Bytes(), &result); err != nil {
		t.Fatalf("stdout is not valid JSON: %v", err)
	}
	if result["version"] != Version {
		t.Fatalf("unexpected version JSON: %#v", result)
	}
}

func TestInitPreservesExistingConfig(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "devdock.yaml")
	if err := os.WriteFile(path, []byte("keep me\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd, err := newRootCommand()
	if err != nil {
		t.Fatal(err)
	}
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetArgs([]string{"init", root})
	err = cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "refusing to overwrite") {
		t.Fatalf("got error %v, want existing-config refusal", err)
	}
	content, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(content) != "keep me\n" {
		t.Fatalf("existing configuration changed: %q", content)
	}
}

func TestInvalidOutputMode(t *testing.T) {
	cmd, err := newRootCommand()
	if err != nil {
		t.Fatal(err)
	}
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetArgs([]string{"--output", "xml", "version"})
	err = cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "invalid --output value") {
		t.Fatalf("got error %v, want invalid-output error", err)
	}
}
