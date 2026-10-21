package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitCreatesConfigAndResolveFindsParent(t *testing.T) {
	root := t.TempDir()
	configPath, err := Init(root)
	if err != nil {
		t.Fatalf("Init() error = %v", err)
	}
	if want := filepath.Join(root, ".chaos", "config.yaml"); configPath != want {
		t.Fatalf("Init() path = %q, want %q", configPath, want)
	}

	nested := filepath.Join(root, "src", "service")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	ctx, err := Resolve(nested, "")
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if ctx.Root != root {
		t.Errorf("Resolve() root = %q, want %q", ctx.Root, root)
	}
	if ctx.Config.Name != filepath.Base(root) {
		t.Errorf("Resolve() name = %q, want %q", ctx.Config.Name, filepath.Base(root))
	}
}

func TestInitDoesNotOverwriteExistingConfig(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, ".chaos", "config.yaml")
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		t.Fatal(err)
	}
	want := []byte("name: keep-me\nversion: 1\n")
	if err := os.WriteFile(configPath, want, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Init(root); err == nil {
		t.Fatal("Init() succeeded; want existing-config error")
	}
	got, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("existing config changed: got %q, want %q", got, want)
	}
}

func TestResolveRequiresProjectMarker(t *testing.T) {
	root := t.TempDir()
	_, err := Resolve(root, "")
	if err == nil || !strings.Contains(err.Error(), "chaos init") {
		t.Fatalf("Resolve() error = %v, want guidance to run chaos init", err)
	}
}

func TestResolveUsesExplicitProjectPath(t *testing.T) {
	first := t.TempDir()
	second := t.TempDir()
	if _, err := Init(second); err != nil {
		t.Fatal(err)
	}
	ctx, err := Resolve(first, second)
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if ctx.Root != second {
		t.Errorf("Resolve() root = %q, want explicit project %q", ctx.Root, second)
	}
}
