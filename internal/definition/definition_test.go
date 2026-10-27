package definition

import (
	"math"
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

func TestValidateTargetBoundaryCases(t *testing.T) {
	tests := []struct {
		name    string
		target  Target
		wantErr bool
	}{
		{name: "localhost defaults", target: Target{Version: SchemaVersion, Name: "local", Type: "http", URL: "http://localhost"}},
		{name: "loopback IPv4 range", target: Target{Version: SchemaVersion, Name: "local", Type: "http", URL: "http://127.200.1.2:65535/health"}},
		{name: "loopback IPv6", target: Target{Version: SchemaVersion, Name: "local", Type: "http", URL: "https://[::1]:8443/health"}},
		{name: "localhost subdomain", target: Target{Version: SchemaVersion, Name: "local", Type: "http", URL: "http://service.localhost:8080/health"}},
		{name: "wrong schema version", target: Target{Version: 2, Name: "local", Type: "http", URL: "http://localhost"}, wantErr: true},
		{name: "invalid target name", target: Target{Version: SchemaVersion, Name: "Upper Case", Type: "http", URL: "http://localhost"}, wantErr: true},
		{name: "unsupported target type", target: Target{Version: SchemaVersion, Name: "local", Type: "tcp", URL: "http://localhost"}, wantErr: true},
		{name: "relative URL", target: Target{Version: SchemaVersion, Name: "local", Type: "http", URL: "/health"}, wantErr: true},
		{name: "unsupported scheme", target: Target{Version: SchemaVersion, Name: "local", Type: "http", URL: "ftp://localhost/file"}, wantErr: true},
		{name: "public IPv4", target: Target{Version: SchemaVersion, Name: "local", Type: "http", URL: "http://192.0.2.1:8080"}, wantErr: true},
		{name: "lookalike localhost name", target: Target{Version: SchemaVersion, Name: "local", Type: "http", URL: "http://localhost.example.test"}, wantErr: true},
		{name: "credentials", target: Target{Version: SchemaVersion, Name: "local", Type: "http", URL: "http://user:secret@localhost"}, wantErr: true},
		{name: "invalid port", target: Target{Version: SchemaVersion, Name: "local", Type: "http", URL: "http://localhost:not-a-port"}, wantErr: true},
		{name: "port too high", target: Target{Version: SchemaVersion, Name: "local", Type: "http", URL: "http://localhost:65536"}, wantErr: true},
		{name: "port zero", target: Target{Version: SchemaVersion, Name: "local", Type: "http", URL: "http://localhost:0"}, wantErr: true},
		{name: "fragment", target: Target{Version: SchemaVersion, Name: "local", Type: "http", URL: "http://localhost/health#fragment"}, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateTarget(test.target)
			if (err != nil) != test.wantErr {
				t.Fatalf("ValidateTarget() error = %v, wantErr %v", err, test.wantErr)
			}
		})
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

func TestValidateExperimentBoundaryCases(t *testing.T) {
	valid := Experiment{
		Version:  SchemaVersion,
		Name:     "edge-case",
		Target:   "local-api",
		Duration: "30s",
		Fault:    Fault{Type: "latency", Delay: "200ms"},
	}
	tests := []struct {
		name    string
		mutate  func(*Experiment)
		wantErr bool
	}{
		{name: "minimum valid duration", mutate: func(experiment *Experiment) { experiment.Duration = "1ns" }},
		{name: "maximum valid duration", mutate: func(experiment *Experiment) { experiment.Duration = MaxExperimentLength.String() }},
		{name: "maximum valid latency", mutate: func(experiment *Experiment) { experiment.Fault.Delay = MaxLatencyDelay.String() }},
		{name: "duration missing", mutate: func(experiment *Experiment) { experiment.Duration = "" }, wantErr: true},
		{name: "duration invalid", mutate: func(experiment *Experiment) { experiment.Duration = "soon" }, wantErr: true},
		{name: "duration zero", mutate: func(experiment *Experiment) { experiment.Duration = "0s" }, wantErr: true},
		{name: "duration negative", mutate: func(experiment *Experiment) { experiment.Duration = "-1s" }, wantErr: true},
		{name: "duration above maximum", mutate: func(experiment *Experiment) { experiment.Duration = "5m1ns" }, wantErr: true},
		{name: "latency missing", mutate: func(experiment *Experiment) { experiment.Fault.Delay = "" }, wantErr: true},
		{name: "latency zero", mutate: func(experiment *Experiment) { experiment.Fault.Delay = "0s" }, wantErr: true},
		{name: "latency negative", mutate: func(experiment *Experiment) { experiment.Fault.Delay = "-1ms" }, wantErr: true},
		{name: "latency invalid", mutate: func(experiment *Experiment) { experiment.Fault.Delay = "later" }, wantErr: true},
		{name: "latency above maximum", mutate: func(experiment *Experiment) { experiment.Fault.Delay = "10s1ns" }, wantErr: true},
		{name: "latency with probability", mutate: func(experiment *Experiment) { experiment.Fault.Probability = 0.5 }, wantErr: true},
		{name: "error probability minimum", mutate: func(experiment *Experiment) {
			experiment.Fault = Fault{Type: "error-rate", Probability: math.SmallestNonzeroFloat64}
		}},
		{name: "error probability maximum", mutate: func(experiment *Experiment) { experiment.Fault = Fault{Type: "error-rate", Probability: 1} }},
		{name: "error probability zero", mutate: func(experiment *Experiment) { experiment.Fault = Fault{Type: "error-rate", Probability: 0} }, wantErr: true},
		{name: "error probability negative", mutate: func(experiment *Experiment) { experiment.Fault = Fault{Type: "error-rate", Probability: -0.1} }, wantErr: true},
		{name: "error probability above one", mutate: func(experiment *Experiment) { experiment.Fault = Fault{Type: "error-rate", Probability: 1.01} }, wantErr: true},
		{name: "error probability NaN", mutate: func(experiment *Experiment) { experiment.Fault = Fault{Type: "error-rate", Probability: math.NaN()} }, wantErr: true},
		{name: "error probability infinity", mutate: func(experiment *Experiment) { experiment.Fault = Fault{Type: "error-rate", Probability: math.Inf(1)} }, wantErr: true},
		{name: "error-rate with delay", mutate: func(experiment *Experiment) {
			experiment.Fault = Fault{Type: "error-rate", Delay: "1ms", Probability: 0.5}
		}, wantErr: true},
		{name: "unknown fault", mutate: func(experiment *Experiment) { experiment.Fault.Type = "cpu" }, wantErr: true},
		{name: "invalid experiment name", mutate: func(experiment *Experiment) { experiment.Name = "Bad_Name" }, wantErr: true},
		{name: "invalid target reference", mutate: func(experiment *Experiment) { experiment.Target = "../other" }, wantErr: true},
		{name: "unsupported version", mutate: func(experiment *Experiment) { experiment.Version++ }, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			experiment := valid
			test.mutate(&experiment)
			err := ValidateExperiment(experiment)
			if (err != nil) != test.wantErr {
				t.Fatalf("ValidateExperiment() error = %v, wantErr %v", err, test.wantErr)
			}
		})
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
