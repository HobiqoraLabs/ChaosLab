package cmd

import "testing"

func TestBuildVersionPrefersLinkedVersion(t *testing.T) {
	original := version
	t.Cleanup(func() { version = original })

	version = "v9.9.9"
	if got := buildVersion(); got != "v9.9.9" {
		t.Fatalf("buildVersion() = %q; want v9.9.9", got)
	}

	version = ""
	if got := buildVersion(); got == "" {
		t.Fatal("buildVersion() returned an empty version")
	}
}
