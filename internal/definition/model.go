// Package definition owns the YAML models and validation for targets and experiments.
// It describes experiments only; it does not contact targets or inject faults.
package definition

import (
	"fmt"
	"math"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	SchemaVersion       = 1
	MaxExperimentLength = 5 * time.Minute
	MaxLatencyDelay     = 10 * time.Second
	// MaxRequestsPerRun caps eligible proxy requests for one experiment.
	MaxRequestsPerRun = 1000
	// MaxRequestsPerSecond applies to any rolling one-second window.
	MaxRequestsPerSecond = 20
	// MaxConcurrentRequests bounds simultaneous eligible proxy requests.
	MaxConcurrentRequests = 32
)

var namePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// Target describes an explicitly named service Chaos Lab may observe or exercise.
// The initial schema accepts loopback HTTP endpoints only.
type Target struct {
	Version int    `yaml:"version"`
	Name    string `yaml:"name"`
	Type    string `yaml:"type"`
	URL     string `yaml:"url"`
}

// Experiment describes a bounded fault plan. It is not executable by itself.
type Experiment struct {
	Version  int    `yaml:"version"`
	Name     string `yaml:"name"`
	Target   string `yaml:"target"`
	Duration string `yaml:"duration"`
	Fault    Fault  `yaml:"fault"`
}

// Fault describes one supported fault shape without applying it.
type Fault struct {
	Type        string  `yaml:"type"`
	Delay       string  `yaml:"delay,omitempty"`
	Probability float64 `yaml:"probability,omitempty"`
}

// ValidateTarget checks the target schema and restricts the first adapter to loopback HTTP.
func ValidateTarget(target Target) error {
	if target.Version != SchemaVersion {
		return fmt.Errorf("unsupported target version %d", target.Version)
	}
	if err := validateName(target.Name); err != nil {
		return fmt.Errorf("invalid target name: %w", err)
	}
	if target.Type != "http" {
		return fmt.Errorf("unsupported target type %q (supported: http)", target.Type)
	}
	parsed, err := url.Parse(target.URL)
	if err != nil || parsed.Scheme == "" || parsed.Hostname() == "" {
		return fmt.Errorf("target URL must be an absolute http:// or https:// URL")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("target URL scheme must be http or https")
	}
	if parsed.User != nil {
		return fmt.Errorf("target URL must not contain credentials")
	}
	if parsed.Fragment != "" || parsed.RawFragment != "" {
		return fmt.Errorf("target URL must not contain a fragment")
	}
	if port := parsed.Port(); port != "" {
		number, err := strconv.Atoi(port)
		if err != nil || number < 1 || number > 65535 {
			return fmt.Errorf("target URL port must be between 1 and 65535")
		}
	}
	if !IsLoopbackHost(parsed.Hostname()) {
		return fmt.Errorf("target URL must point to localhost or a loopback IP address")
	}
	return nil
}

// ValidateExperiment checks schema, duration limits, target reference syntax, and fault parameters.
func ValidateExperiment(experiment Experiment) error {
	if experiment.Version != SchemaVersion {
		return fmt.Errorf("unsupported experiment version %d", experiment.Version)
	}
	if err := validateName(experiment.Name); err != nil {
		return fmt.Errorf("invalid experiment name: %w", err)
	}
	if err := validateName(experiment.Target); err != nil {
		return fmt.Errorf("invalid target reference: %w", err)
	}
	duration, err := time.ParseDuration(experiment.Duration)
	if err != nil || duration <= 0 {
		return fmt.Errorf("duration must be a positive Go duration such as 30s")
	}
	if duration > MaxExperimentLength {
		return fmt.Errorf("duration exceeds the %s maximum", MaxExperimentLength)
	}

	switch experiment.Fault.Type {
	case "latency":
		delay, err := time.ParseDuration(experiment.Fault.Delay)
		if err != nil || delay <= 0 {
			return fmt.Errorf("latency fault requires a positive delay such as 200ms")
		}
		if delay > MaxLatencyDelay {
			return fmt.Errorf("latency delay exceeds the %s maximum", MaxLatencyDelay)
		}
		if experiment.Fault.Probability != 0 {
			return fmt.Errorf("latency fault cannot set probability")
		}
	case "error-rate":
		if experiment.Fault.Delay != "" {
			return fmt.Errorf("error-rate fault cannot set delay")
		}
		if math.IsNaN(experiment.Fault.Probability) || experiment.Fault.Probability <= 0 || experiment.Fault.Probability > 1 {
			return fmt.Errorf("error-rate probability must be greater than 0 and at most 1")
		}
	default:
		return fmt.Errorf("unsupported fault type %q (supported: latency, error-rate)", experiment.Fault.Type)
	}
	return nil
}

func validateName(name string) error {
	if !namePattern.MatchString(name) {
		return fmt.Errorf("use 1-63 lowercase letters, numbers, or hyphens; start with a letter or number")
	}
	return nil
}

// IsLoopbackHost reports whether host is localhost, a .localhost name, or a loopback IP.
func IsLoopbackHost(host string) bool {
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
