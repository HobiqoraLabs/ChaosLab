package definition

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/amansinghnishad/ChaosLab/internal/project"
)

func TestValidateTargetAcceptsLoopbackHTTP(t *testing.T) {
	target := Target{Version: SchemaVersion, Name: "api-local", Type: "http", URL: "http://127.0.0.1:8080/health"}
	if err := ValidateTarget(target); err != nil {
		t.Fatalf("ValidateTarget() error = %v", err)
	}
}

func TestValidateTargetRejectsNonLoopbackAndCredentials(t *testing.T) {
	cases := []Target{
		{Version: SchemaVersion, Name: "remote", Type: "http", URL: "https://example.com"},
		{Version: SchemaVersion, Name: "credentialed", Type: "http", URL: "http://user:pass@localhost:8080"},
	}
	for _, target := range cases {
		if err := ValidateTarget(target); err == nil {
			t.Errorf("ValidateTarget(%+v) succeeded; want error", target)
		}
	}
}

func TestValidateExperimentEnforcesLimits(t *testing.T) {
	valid := Experiment{
		Version:  SchemaVersion,
		Name:     "cache-latency",
		Target:   "api-local",
		Duration: "30s",
		Fault:    Fault{Type: "latency", Delay: "200ms"},
	}
	if err := ValidateExperiment(valid); err != nil {
		t.Fatalf("ValidateExperiment() error = %v", err)
	}

	tooLong := valid
	tooLong.Duration = "6m"
	if err := ValidateExperiment(tooLong); err == nil || !strings.Contains(err.Error(), "maximum") {
		t.Errorf("ValidateExperiment(tooLong) error = %v, want maximum-duration error", err)
	}
	badProbability := valid
	badProbability.Fault = Fault{Type: "error-rate", Probability: 1.1}
	if err := ValidateExperiment(badProbability); err == nil {
		t.Error("ValidateExperiment(badProbability) succeeded; want error")
	}
}

func TestSaveAndListDefinitions(t *testing.T) {
	root := t.TempDir()
	configPath, err := project.Init(root)
	if err != nil {
		t.Fatal(err)
	}
	ctx, err := project.Resolve(root, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SaveTarget(ctx, Target{Version: SchemaVersion, Name: "api-local", Type: "http", URL: "http://localhost:8080"}); err != nil {
		t.Fatalf("SaveTarget() error = %v", err)
	}
	if _, err := SaveExperiment(ctx, Experiment{
		Version:  SchemaVersion,
		Name:     "api-latency",
		Target:   "api-local",
		Duration: "30s",
		Fault: Fault{
			Type:  "latency",
			Delay: "200ms",
		},
	}); err != nil {
		t.Fatalf("SaveExperiment() error = %v", err)
	}
	targets, err := ListTargets(ctx)
	if err != nil || len(targets) != 1 || targets[0].Name != "api-local" {
		t.Fatalf("ListTargets() = %+v, %v", targets, err)
	}
	experiments, err := ListExperiments(ctx)
	if err != nil || len(experiments) != 1 || experiments[0].Name != "api-latency" {
		t.Fatalf("ListExperiments() = %+v, %v", experiments, err)
	}
	if _, err := os.Stat(filepath.Join(root, ".chaos", "config.yaml")); err != nil {
		t.Fatalf("project config %s missing: %v", configPath, err)
	}
}

func TestSaveTargetDoesNotOverwrite(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Init(root); err != nil {
		t.Fatal(err)
	}
	ctx, err := project.Resolve(root, "")
	if err != nil {
		t.Fatal(err)
	}
	target := Target{Version: SchemaVersion, Name: "api-local", Type: "http", URL: "http://localhost:8080"}
	if _, err := SaveTarget(ctx, target); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveTarget(ctx, target); err == nil {
		t.Fatal("SaveTarget() succeeded twice; want existing-file error")
	}
}
