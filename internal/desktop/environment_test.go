package desktop

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/jmeiracorbal/tilt-desktop/internal/environment"
)

func TestEnvironmentCheckDetails(t *testing.T) {
	for _, tc := range []struct {
		check environment.CheckResult
		want []string
	}{
		{environment.CheckResult{Name: "docker", Path: "/usr/bin/docker", Version: "Docker version 28.3.0", Available: true}, []string{"/usr/bin/docker", "Docker version 28.3.0"}},
		{environment.CheckResult{Name: "k3d", Error: "not found"}, []string{"not found", "Install k3d"}},
		{environment.CheckResult{Name: "tilt", Error: "not found"}, []string{"Install Tilt"}},
		{environment.CheckResult{Name: "Docker daemon", Error: "permission denied"}, []string{"permission denied", "Start your Docker runtime"}},
	} {
		output := formatEnvironmentCheck(tc.check)
		for _, want := range tc.want {
			if !strings.Contains(output, want) {
				t.Fatalf("missing %q in %q", want, output)
			}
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
	if panel.status.Text != "Setup required" || len(panel.checks.Objects) != 1 {
		t.Fatal("missing prerequisite is not visible")
	}
	card := panel.checks.Objects[0].(*widget.Card)
	if card.Title != "k3d" || card.Subtitle != "Unavailable" ||
		!strings.Contains(card.Content.(*widget.Label).Text, "Install k3d") {
		t.Fatal("missing prerequisite is not explained")
	}
	test.Tap(panel.retry)
	if rechecks != 1 {
		t.Fatalf("retry requests: %d", rechecks)
	}
	panel.checking()
	if len(panel.checks.Objects) != 0 {
		t.Fatal("stale diagnostic visible while checking")
	}
	panel.show(environment.Report{Ready: true, Checks: []environment.CheckResult{
		{Name: "k3d", Available: true, Path: "/usr/bin/k3d", Version: "v5.8.3"},
	}})
	if panel.status.Text != "Environment ready" || len(panel.checks.Objects) != 1 {
		t.Fatal("successful retry did not replace the previous state")
	}
	card = panel.checks.Objects[0].(*widget.Card)
	if card.Subtitle != "Available" || strings.Contains(card.Content.(*widget.Label).Text, "not found") {
		t.Fatal("successful retry did not replace the previous failure")
	}
}
