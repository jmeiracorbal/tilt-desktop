package desktop

import (
	"context"
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/jmeiracorbal/tilt-desktop/internal/environment"
)

// environmentPanel keeps the setup status visible independently of project
// reconciliation. The shared Go evaluator remains the only source of results.
type environmentPanel struct {
	status  *widget.Label
	details *widget.Label
	retry   *widget.Button
}

func newEnvironmentPanel(recheck func()) *environmentPanel {
	p := &environmentPanel{
		status:  widget.NewLabelWithStyle("Waiting to check dependencies", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		details: widget.NewLabel("Tilt Desktop will check Docker, k3d, Tilt and Docker daemon access in your desktop session."),
		retry:   widget.NewButton("Check again", recheck),
	}
	p.status.Wrapping = fyne.TextWrapWord
	p.details.Wrapping = fyne.TextWrapWord
	return p
}

func (p *environmentPanel) content() fyne.CanvasObject {
	return container.NewBorder(
		container.NewVBox(widget.NewLabelWithStyle("Environment setup", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), p.status),
		p.retry, nil, nil, container.NewVScroll(p.details),
	)
}

func (p *environmentPanel) checking() {
	p.status.SetText("Checking dependencies...")
	p.details.SetText("Checking Docker, k3d, Tilt and Docker daemon access. No changes are made to your system.")
}

func (p *environmentPanel) show(report environment.Report) {
	if report.Ready {
		p.status.SetText("Environment ready")
	} else {
		p.status.SetText("Setup required")
	}
	p.details.SetText(formatEnvironmentReport(report))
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

func formatEnvironmentReport(report environment.Report) string {
	var out strings.Builder
	if report.Ready {
		out.WriteString("Required tools and Docker daemon available. You can register or start a project.\n")
	} else {
		out.WriteString("Environment requirements are not satisfied. Resolve the unavailable requirements and select Check again. The project catalog remains accessible.\n")
	}
	for _, check := range report.Checks {
		status := "Unavailable"
		if check.Available {
			status = "Available"
		}
		fmt.Fprintf(&out, "\n%s: %s\n", check.Name, status)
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
	}
	out.WriteString("\nThis check does not install dependencies or guarantee cluster provisioning.")
	return out.String()
}
