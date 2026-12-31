package discovery

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Project struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Type string `json:"type"`
}

var excludedDirectories = map[string]bool{
	".git": true, ".hg": true, ".svn": true, "vendor": true,
	"node_modules": true, ".venv": true, "venv": true, "target": true,
}

var markers = []struct {
	file string
	name string
}{
	{"go.mod", "go"},
	{"package.json", "node"},
	{"pyproject.toml", "python"},
	{"requirements.txt", "python"},
	{"Cargo.toml", "rust"},
	{"pom.xml", "java"},
	{"build.gradle", "java"},
	{"build.gradle.kts", "java"},
}

func Discover(root string) ([]Project, error) {
	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve discovery root: %w", err)
	}
	info, err := os.Stat(absoluteRoot)
	if err != nil {
		return nil, fmt.Errorf("inspect discovery root: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("discovery root %q is not a directory", root)
	}

	projects := make([]Project, 0)
	err = filepath.WalkDir(absoluteRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != absoluteRoot && excludedDirectories[entry.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk discovery root: %w", err)
	}

	err = filepath.WalkDir(absoluteRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != absoluteRoot && excludedDirectories[entry.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		for _, marker := range markers {
			if entry.Name() == marker.file {
				relative, relErr := filepath.Rel(absoluteRoot, filepath.Dir(path))
				if relErr != nil {
					return relErr
				}
				if relative == "." {
					relative = "."
				}
				name := filepath.Base(filepath.Dir(path))
				if relative == "." {
					name = filepath.Base(absoluteRoot)
				}
				projects = append(projects, Project{
					Name: name,
					Path: filepath.ToSlash(relative),
					Type: marker.name,
				})
				return nil
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("discover projects: %w", err)
	}

	projects = deduplicateProjects(projects)
	return projects, nil
}

func deduplicateProjects(projects []Project) []Project {
	seen := make(map[string]bool)
	result := make([]Project, 0, len(projects))
	for _, project := range projects {
		key := strings.TrimSuffix(project.Path, string(filepath.Separator))
		if seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, project)
	}
	return result
}
