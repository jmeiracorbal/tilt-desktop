package desktop

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"

	"github.com/jmeiracorbal/tilt-desktop/internal/environment"
)

func TestFormatEnvironmentReport(t *testing.T) {
	report := environment.Report{Checks: []environment.CheckResult{
		{Name: "docker", Path: "/usr/bin/docker", Version: "Docker version 28.3.0", Available: true},
		{Name: "k3d", Error: "not found"},
		{Name: "tilt", Error: "not found"},
		{Name: "Docker daemon", Error: "permission denied"},
	}}
	output := formatEnvironmentReport(report)
	for _, want := range []string{
		"requirements are not satisfied", "docker: Available", "/usr/bin/docker",
		"Docker version 28.3.0", "Docker daemon: Unavailable", "permission denied",
		"Install k3d", "Install Tilt", "Start your Docker runtime", "Check again",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("missing %q in %q", want, output)
		}
	}
}

func TestEnvironmentPanelSetupAndRetry(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	rechecks := 0
	panel := newEnvironmentPanel(func() { rechecks++ })
	if panel.content() == nil || panel.status.Text != "Waiting to check dependencies" {
		t.Fatal("setup is not visible before diagnostics")
	}
	panel.checking()
	if panel.status.Text != "Checking dependencies..." {
		t.Fatal("checking state is not visible")
	}
	panel.show(environment.Report{Checks: []environment.CheckResult{
		{Name: "k3d", Error: "not found"},
	}})
	if panel.status.Text != "Setup required" || !strings.Contains(panel.details.Text, "Install k3d") {
		t.Fatal("missing prerequisite is not explained")
	}
	test.Tap(panel.retry)
	if rechecks != 1 {
		t.Fatalf("retry requests: %d", rechecks)
	}
	panel.checking()
	panel.show(environment.Report{Ready: true, Checks: []environment.CheckResult{
		{Name: "k3d", Available: true, Path: "/usr/bin/k3d", Version: "v5.8.3"},
	}})
	if panel.status.Text != "Environment ready" || strings.Contains(panel.details.Text, "not found") ||
		!strings.Contains(panel.details.Text, "k3d: Available") {
		t.Fatal("successful retry did not replace the previous failure")
	}
}
