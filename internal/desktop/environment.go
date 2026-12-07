package desktop

import (
	"context"
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/jmeiracorbal/tilt-desktop/internal/environment"
)

// environmentPanel keeps setup visible independently of project
// reconciliation. The shared Go evaluator remains the only source of results.
type environmentPanel struct {
	status  *widget.Label
	details *widget.Label
	checks  *fyne.Container
	retry   *widget.Button
}

func newEnvironmentPanel(recheck func()) *environmentPanel {
	p := &environmentPanel{
		status:  widget.NewLabelWithStyle("Waiting to check dependencies", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		details: widget.NewLabel("Tilt Desktop will check Docker, k3d, Tilt and Docker daemon access in your desktop session."),
		checks:  container.NewVBox(),
		retry:   widget.NewButtonWithIcon("Check again", theme.ViewRefreshIcon(), recheck),
	}
	p.status.Wrapping = fyne.TextWrapWord
	p.details.Wrapping = fyne.TextWrapWord
	return p
}

func (p *environmentPanel) content() fyne.CanvasObject {
	return container.NewBorder(
		container.NewVBox(widget.NewLabelWithStyle("Environment setup", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), p.status, p.details, widget.NewSeparator()),
		container.NewHBox(layout.NewSpacer(), p.retry), nil, nil, container.NewVScroll(p.checks),
	)
}

func (p *environmentPanel) checking() {
	p.status.Importance = widget.MediumImportance
	p.status.SetText("Checking dependencies...")
	p.details.SetText("Checking Docker, k3d, Tilt and Docker daemon access. No changes are made to your system.")
	p.checks.RemoveAll()
	p.checks.Refresh()
}

func (p *environmentPanel) show(report environment.Report) {
	if report.Ready {
		p.status.Importance = widget.SuccessImportance
		p.status.SetText("Environment ready")
		p.details.SetText("Required tools and Docker daemon available. You can register or start a project.")
	} else {
		p.status.Importance = widget.WarningImportance
		p.status.SetText("Setup required")
		p.details.SetText("Resolve unavailable requirements and select Check again. Your project catalog remains accessible.")
	}
	p.checks.RemoveAll()
	for _, check := range report.Checks {
		status := "Unavailable"
		if check.Available {
			status = "Available"
		}
		label := widget.NewLabel(formatEnvironmentCheck(check))
		label.Wrapping = fyne.TextWrapWord
		label.Selectable = true
		p.checks.Add(widget.NewCard(check.Name, status, label))
	}
	p.checks.Refresh()
}

// initializeEnvironment runs when the application's event loop starts.
// Reconciliation remains a separate operation with its own requirements.
func (v *view) initializeEnvironment() {
	v.checkDesktopEnvironment(v.refreshAll)
}

func (v *view) showEnvironment() {
	v.checkDesktopEnvironment(nil)
}

func (v *view) checkDesktopEnvironment(after func()) {
	if v.busy {
		return
	}
	v.environment.checking()
	var report environment.Report
	v.execute("Checking environment", func(ctx context.Context) error {
		report = v.checkEnvironment(ctx)
		return nil
	}, func() {
		v.environment.show(report)
		if after != nil {
			after()
		}
	})
}

func formatEnvironmentCheck(check environment.CheckResult) string {
	var out strings.Builder
	if check.Path != "" {
		fmt.Fprintf(&out, "Path: %s\n", check.Path)
	}
	if check.Version != "" {
		fmt.Fprintf(&out, "Version: %s\n", check.Version)
	}
	if check.OSType != "" {
		fmt.Fprintf(&out, "Container OS: %s\n", check.OSType)
	}
	if check.Error != "" {
		fmt.Fprintf(&out, "Error: %s\n", check.Error)
	}
	if !check.Available {
		switch check.Name {
		case string(environment.Docker):
			out.WriteString("Make the Docker CLI available in your desktop session.\n")
		case string(environment.K3d):
			out.WriteString("Install k3d or make its executable available on PATH.\n")
		case string(environment.Tilt):
			out.WriteString("Install Tilt or make its executable available on PATH.\n")
		case "Docker daemon":
			out.WriteString("Start your Docker runtime and verify that the current user can access a Linux-container daemon.\n")
		}
	}
	return strings.TrimSpace(out.String())
}
