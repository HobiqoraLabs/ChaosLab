package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"
)

const configRelativePath = ".chaos/config.yaml"

// Config is the project-local Chaos Lab configuration.
type Config struct {
	Name    string `yaml:"name"`
	Version int    `yaml:"version"`
}

// Context identifies a project and the location of its configuration.
type Context struct {
	Root       string
	ConfigPath string
	Config     Config
}

// Init creates a starter project config without replacing existing files.
func Init(directory string) (string, error) {
	root, err := filepath.Abs(directory)
	if err != nil {
		return "", fmt.Errorf("resolve project directory: %w", err)
	}
	info, err := os.Stat(root)
	if err != nil {
		return "", fmt.Errorf("inspect project directory: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("project path %q is not a directory", root)
	}

	configPath := filepath.Join(root, filepath.FromSlash(configRelativePath))
	if _, err := os.Stat(configPath); err == nil {
		return "", fmt.Errorf("Chaos Lab config already exists at %s", configPath)
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("check for existing config: %w", err)
	}

	name := filepath.Base(root)
	if name == "." || name == string(filepath.Separator) || strings.TrimSpace(name) == "" {
		name = "my-project"
	}
	data, err := yaml.Marshal(Config{Name: name, Version: 1})
	if err != nil {
		return "", fmt.Errorf("encode project config: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		return "", fmt.Errorf("create Chaos Lab directory: %w", err)
	}
	file, err := os.OpenFile(configPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", fmt.Errorf("create project config: %w", err)
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		_ = os.Remove(configPath)
		return "", fmt.Errorf("write project config: %w", err)
	}
	if err := file.Close(); err != nil {
		return "", fmt.Errorf("close project config: %w", err)
	}
	return configPath, nil
}

// Resolve finds a project from an explicit directory or by walking upward from cwd.
// An empty explicitPath starts at cwd; directory names alone never identify a project.
func Resolve(cwd, explicitPath string) (Context, error) {
	start := cwd
	if explicitPath != "" {
		start = explicitPath
	}
	abs, err := filepath.Abs(start)
	if err != nil {
		return Context{}, fmt.Errorf("resolve project path: %w", err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return Context{}, fmt.Errorf("inspect project path: %w", err)
	}
	if !info.IsDir() {
		return Context{}, fmt.Errorf("project path %q is not a directory", abs)
	}

	for dir := abs; ; dir = filepath.Dir(dir) {
		configPath := filepath.Join(dir, filepath.FromSlash(configRelativePath))
		if _, err := os.Stat(configPath); err == nil {
			data, readErr := os.ReadFile(configPath)
			if readErr != nil {
				return Context{}, fmt.Errorf("read project config %s: %w", configPath, readErr)
			}
			var config Config
			if err := yaml.Unmarshal(data, &config); err != nil {
				return Context{}, fmt.Errorf("parse project config %s: %w", configPath, err)
			}
			if strings.TrimSpace(config.Name) == "" {
				return Context{}, fmt.Errorf("project config %s is missing a name", configPath)
			}
			if config.Version != 1 {
				return Context{}, fmt.Errorf("project config %s has unsupported version %d", configPath, config.Version)
			}
			return Context{Root: dir, ConfigPath: configPath, Config: config}, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return Context{}, fmt.Errorf("check project config %s: %w", configPath, err)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
	}
	if explicitPath != "" {
		return Context{}, fmt.Errorf("no %s found at or above --project path %s", configRelativePath, abs)
	}
	return Context{}, fmt.Errorf("no %s found at or above current directory %s; run `chaos init` or pass --project", configRelativePath, abs)
}
