package desktop

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/jmeiracorbal/tilt-desktop/internal/application"
	"github.com/jmeiracorbal/tilt-desktop/internal/desktop/appearance"
	"github.com/jmeiracorbal/tilt-desktop/internal/environment"
)

// Preview variants are fixed only for deterministic headless rendering.
// Production uses the variant supplied by Fyne's system appearance settings.
type previewTheme struct {
	fyne.Theme
	variant fyne.ThemeVariant
}

func (p previewTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	return p.Theme.Color(name, p.variant)
}

func TestDesktopPreview(t *testing.T) {
	for _, tc := range []struct {
		name string
		variant fyne.ThemeVariant
	}{
		{"light", theme.VariantLight},
		{"dark", theme.VariantDark},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := test.NewApp()
			defer app.Quit()
			app.Settings().SetTheme(previewTheme{Theme: appearance.Current().Theme(), variant: tc.variant})
			backend := &stubBackend{entries: []application.State{{
				ProjectID: "td-example", Directory: "/workspace/example", ClusterName: "td-example",
				Registered: true, Phase: "idle",
			}}}
			window, err := NewWindow(app, backend, readyEnvironment)
			if err != nil {
				t.Fatal(err)
			}
			defer window.Close()
			window.Resize(fyne.NewSize(1100, 740))
			window.Show()
			menu := window.MainMenu()
			if menu == nil || len(menu.Items) != 4 {
				t.Fatal("desktop menu is missing")
			}
			project := menu.Items[1]
			if project.Label != "Project" || project.Items[0].Disabled || !project.Items[1].Disabled || project.Items[2].Disabled {
				t.Fatal("menu availability does not match idle project state")
			}
			savePreview(t, tc.name+"-workspace", window.Canvas().Capture())
			viewMenu := menu.Items[2]
			viewMenu.Items[1].Action()
			savePreview(t, tc.name+"-resources", window.Canvas().Capture())

			panel := newEnvironmentPanel(func() {})
			panel.show(environment.Report{Checks: []environment.CheckResult{
				{Name: "docker", Available: true, Path: "/usr/bin/docker", Version: "Docker version 28.3.0"},
				{Name: "k3d", Error: "not found"},
				{Name: "tilt", Available: true, Version: "v0.35.0"},
				{Name: "Docker daemon", Available: true, OSType: "linux", Version: "28.3.0"},
			}})
			setupWindow := app.NewWindow("Environment")
			defer setupWindow.Close()
			setupWindow.SetContent(panel.content())
			setupWindow.Resize(fyne.NewSize(820, 740))
			setupWindow.Show()
			savePreview(t, tc.name+"-setup", setupWindow.Canvas().Capture())
		})
	}
}

func TestMenuActionHonorsButtonAvailability(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	calls := 0
	button := widget.NewButton("Start", func() { calls++ })
	v := &view{}
	item := v.actionMenuItem("Start", button)
	button.Disable()
	item.Action()
	if calls != 0 {
		t.Fatal("disabled menu action invoked the backend")
	}
	button.Enable()
	item.Action()
	if calls != 1 {
		t.Fatal("enabled menu action did not run")
	}
}

func savePreview(t *testing.T, name string, img image.Image) {
	t.Helper()
	b := img.Bounds()
	if b.Dx() < 100 || b.Dy() < 100 {
		t.Fatal("preview has invalid dimensions")
	}
	first := color.NRGBAModel.Convert(img.At(b.Min.X, b.Min.Y))
	var varied bool
	for y := b.Min.Y; y < b.Max.Y && !varied; y += 4 {
		for x := b.Min.X; x < b.Max.X; x += 4 {
			if color.NRGBAModel.Convert(img.At(x, y)) != first {
				varied = true
				break
			}
		}
	}
	if !varied {
		t.Fatal("preview rendered a blank canvas")
	}
	dir := os.Getenv("TILT_DESKTOP_PREVIEW_DIR")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	encodeErr := png.Encode(f, img)
	closeErr := f.Close()
	if encodeErr != nil {
		t.Fatal(encodeErr)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
}
