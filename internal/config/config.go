package config

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/FreeOps-Tools/devdock/internal/discovery"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Version     string      `yaml:"version"`
	Workspace   Workspace   `yaml:"workspace"`
	Projects    []Project   `yaml:"projects,omitempty"`
	Runtime     Runtime     `yaml:"runtime,omitempty"`
	Services    []Service   `yaml:"services,omitempty"`
	Security    Security    `yaml:"security,omitempty"`
	Diagnostics Diagnostics `yaml:"diagnostics,omitempty"`
}

type Workspace struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description,omitempty"`
}

type Project struct {
	Name string `yaml:"name" json:"name"`
	Path string `yaml:"path" json:"path"`
	Type string `yaml:"type" json:"type"`
}

type Runtime struct {
	Provider string `yaml:"provider,omitempty"`
	File     string `yaml:"file,omitempty"`
}

type Service struct {
	Name      string   `yaml:"name"`
	Project   string   `yaml:"project,omitempty"`
	DependsOn []string `yaml:"depends_on,omitempty"`
}

type Security struct {
	Enabled bool `yaml:"enabled"`
}

type Diagnostics struct {
	Enabled bool `yaml:"enabled"`
}

func Default(name string, projects []discovery.Project) Config {
	cfgProjects := make([]Project, 0, len(projects))
	for _, project := range projects {
		cfgProjects = append(cfgProjects, Project{
			Name: project.Name,
			Path: project.Path,
			Type: project.Type,
		})
	}

	return Config{
		Version: "1",
		Workspace: Workspace{
			Name: name,
		},
		Projects:    cfgProjects,
		Diagnostics: Diagnostics{Enabled: true},
	}
}

func Load(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("open configuration %q: %w", path, err)
	}
	defer file.Close()

	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)

	var cfg Config
	if err := decoder.Decode(&cfg); err != nil {
		if err == io.EOF {
			return Config{}, fmt.Errorf("configuration %q is empty", path)
		}
		return Config{}, fmt.Errorf("parse configuration %q: %w", path, err)
	}

	root := filepath.Dir(path)
	if err := Validate(cfg, root); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func Save(path string, cfg Config) error {
	if err := Validate(cfg, filepath.Dir(path)); err != nil {
		return err
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("encode configuration: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write configuration %q: %w", path, err)
	}
	return nil
}

func Validate(cfg Config, root string) error {
	if cfg.Version != "1" {
		return fmt.Errorf("unsupported configuration version %q; expected \"1\"", cfg.Version)
	}
	if strings.TrimSpace(cfg.Workspace.Name) == "" {
		return fmt.Errorf("workspace name is required")
	}

	projectNames := make(map[string]string, len(cfg.Projects))
	for i, project := range cfg.Projects {
		if strings.TrimSpace(project.Name) == "" {
			return fmt.Errorf("projects[%d].name is required", i)
		}
		if strings.TrimSpace(project.Path) == "" {
			return fmt.Errorf("project %q: path is required", project.Name)
		}
		if _, exists := projectNames[project.Name]; exists {
			return fmt.Errorf("duplicate project name %q", project.Name)
		}
		projectNames[project.Name] = project.Path

		resolved, err := ResolveWorkspacePath(root, project.Path)
		if err != nil {
			return fmt.Errorf("project %q: %w", project.Name, err)
		}
		if _, err := os.Stat(resolved); err != nil {
			return fmt.Errorf("project %q path %q is unavailable: %w", project.Name, project.Path, err)
		}
	}

	for i, service := range cfg.Services {
		if strings.TrimSpace(service.Name) == "" {
			return fmt.Errorf("services[%d].name is required", i)
		}
		if service.Project != "" {
			if _, exists := projectNames[service.Project]; !exists {
				return fmt.Errorf("service %q references unknown project %q", service.Name, service.Project)
			}
		}
		for _, dependency := range service.DependsOn {
			found := false
			for _, other := range cfg.Services {
				if other.Name == dependency {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("service %q references unknown dependency %q", service.Name, dependency)
			}
		}
	}
	return nil
}

func ResolveWorkspacePath(root, path string) (string, error) {
	if filepath.IsAbs(path) {
		return filepath.Clean(path), nil
	}

	resolved, err := filepath.Abs(filepath.Join(root, path))
	if err != nil {
		return "", fmt.Errorf("resolve path %q: %w", path, err)
	}
	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolve workspace root: %w", err)
	}
	relative, err := filepath.Rel(absoluteRoot, resolved)
	if err != nil {
		return "", fmt.Errorf("check path %q: %w", path, err)
	}
	if relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path %q escapes workspace root", path)
	}
	return resolved, nil
}

func ResolvePath(explicit string, args []string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	if len(args) == 1 {
		return args[0], nil
	}

	if _, err := os.Stat("devdock.yaml"); err == nil {
		return "devdock.yaml", nil
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("check devdock.yaml: %w", err)
	}
	return "", fmt.Errorf("configuration not found; specify --config or devdock.yaml")
}
