package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/amansinghnishad/ChaosLab/internal/definition"
	"github.com/amansinghnishad/ChaosLab/internal/project"
)

func TestTargetShowDisplaysRegisteredTarget(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Init(root); err != nil {
		t.Fatal(err)
	}
	ctx, err := project.Resolve(root, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := definition.SaveTarget(ctx, definition.Target{
		Version: definition.SchemaVersion,
		Name:    "local-api",
		Type:    "http",
		URL:     "http://127.0.0.1:8080/health",
	}); err != nil {
		t.Fatal(err)
	}

	previousProjectPath := projectPath
	projectPath = root
	t.Cleanup(func() { projectPath = previousProjectPath })
	var output bytes.Buffer
	targetShowCmd.SetOut(&output)
	t.Cleanup(func() { targetShowCmd.SetOut(nil) })

	if err := targetShowCmd.RunE(targetShowCmd, []string{"local-api"}); err != nil {
		t.Fatalf("target show returned error: %v", err)
	}
	for _, want := range []string{"Target:  local-api", "Type:    http", "URL:     http://127.0.0.1:8080/health", "Project: " + ctx.Config.Name} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("target show output %q does not contain %q", output.String(), want)
		}
	}
}

func TestTargetShowReportsMissingTarget(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Init(root); err != nil {
		t.Fatal(err)
	}
	previousProjectPath := projectPath
	projectPath = root
	t.Cleanup(func() { projectPath = previousProjectPath })

	if err := targetShowCmd.RunE(targetShowCmd, []string{"missing"}); err == nil {
		t.Fatal("target show succeeded for an unknown target")
	}
}
