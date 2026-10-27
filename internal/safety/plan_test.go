package safety

import (
	"testing"

	"github.com/amansinghnishad/ChaosLab/internal/definition"
	"github.com/amansinghnishad/ChaosLab/internal/project"
)

func TestBuildPlanReturnsValidatedReadOnlyPreview(t *testing.T) {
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
	if _, err := definition.SaveExperiment(ctx, definition.Experiment{
		Version:  definition.SchemaVersion,
		Name:     "api-latency",
		Target:   "local-api",
		Duration: "30s",
		Fault:    definition.Fault{Type: "latency", Delay: "200ms"},
	}); err != nil {
		t.Fatal(err)
	}

	plan, err := BuildPlan(ctx, "api-latency")
	if err != nil {
		t.Fatalf("BuildPlan() error = %v", err)
	}
	if plan.ProjectName != ctx.Config.Name || plan.Target.Name != "local-api" || plan.Duration.String() != "30s" {
		t.Fatalf("BuildPlan() returned unexpected scope: %+v", plan)
	}
	if plan.MaxRequests != definition.MaxRequestsPerRun || plan.MaxRequestsPerSecond != definition.MaxRequestsPerSecond || plan.MaxConcurrentRequests != definition.MaxConcurrentRequests {
		t.Errorf("BuildPlan() request limits = %d total, %d per second, %d concurrent", plan.MaxRequests, plan.MaxRequestsPerSecond, plan.MaxConcurrentRequests)
	}
	if len(plan.Checks) == 0 || len(plan.NotChecked) == 0 {
		t.Fatalf("BuildPlan() must distinguish validations from work not performed: %+v", plan)
	}
}

func TestBuildPlanRejectsMissingExperiment(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Init(root); err != nil {
		t.Fatal(err)
	}
	ctx, err := project.Resolve(root, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildPlan(ctx, "does-not-exist"); err == nil {
		t.Fatal("BuildPlan() succeeded for a missing experiment")
	}
}
