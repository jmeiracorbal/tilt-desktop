package appearance

import (
	"image/color"
	"math"
	"runtime"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"

	"github.com/jmeiracorbal/tilt-desktop/internal/desktop/appearance/darwin"
	"github.com/jmeiracorbal/tilt-desktop/internal/desktop/appearance/internal/profile"
	"github.com/jmeiracorbal/tilt-desktop/internal/desktop/appearance/linux"
	"github.com/jmeiracorbal/tilt-desktop/internal/desktop/appearance/windows"
)

func TestPlatformTheme(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	profiles := map[string]profile.Spec{
		"darwin": darwin.Profile(),
		"windows": windows.Profile(),
		"linux": linux.Profile(),
	}
	if Current() != profiles[runtime.GOOS] {
		t.Fatal("incorrect profile for the compilation target")
	}
	for _, spec := range profiles {
		t.Run(spec.Name, func(t *testing.T) {
			testProfile(t, spec)
		})
	}
}

func testProfile(t *testing.T, spec profile.Spec) {
	t.Helper()
	if spec.SidebarFraction <= 0 || spec.SidebarFraction >= 1 {
		t.Fatalf("invalid platform profile: %+v", spec)
	}
	th := newTheme(spec)
	if th.Size(theme.SizeNameButtonRadius) != spec.Radius || th.Size(theme.SizeNameText) != spec.Text {
		t.Fatal("platform metrics were not applied")
	}
	if th.Color(theme.ColorNameBackground, theme.VariantLight) == th.Color(theme.ColorNameBackground, theme.VariantDark) {
		t.Fatal("light and dark palettes must differ")
	}
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		for _, pair := range [][2]fyne.ThemeColorName{
			{theme.ColorNameForeground, theme.ColorNameBackground},
			{theme.ColorNameForeground, theme.ColorNameButton},
			{theme.ColorNameForeground, theme.ColorNameHeaderBackground},
			{theme.ColorNamePlaceHolder, theme.ColorNameBackground},
			{theme.ColorNamePrimary, theme.ColorNameBackground},
			{theme.ColorNameForegroundOnPrimary, theme.ColorNamePrimary},
			{theme.ColorNameError, theme.ColorNameBackground},
			{theme.ColorNameSuccess, theme.ColorNameBackground},
			{theme.ColorNameWarning, theme.ColorNameBackground},
			{theme.ColorNameForegroundOnError, theme.ColorNameError},
			{theme.ColorNameForegroundOnSuccess, theme.ColorNameSuccess},
			{theme.ColorNameForegroundOnWarning, theme.ColorNameWarning},
		} {
			ratio := contrast(th.Color(pair[0], variant), th.Color(pair[1], variant))
			if ratio < 4.5 {
				t.Errorf("variant %v: %s against %s has contrast %.2f", variant, pair[0], pair[1], ratio)
			}
		}
	}
	if th.Font(fyne.TextStyle{}) == nil || th.Font(fyne.TextStyle{Monospace: true}) == nil {
		t.Fatal("shared typography is unavailable")
	}
}

func contrast(a, b color.Color) float64 {
	luminance := func(c color.Color) float64 {
		r, g, b, _ := c.RGBA()
		channel := func(v uint32) float64 {
			x := float64(v) / 65535
			if x <= 0.04045 {
				return x / 12.92
			}
			return math.Pow((x+0.055)/1.055, 2.4)
		}
		return 0.2126*channel(r) + 0.7152*channel(g) + 0.0722*channel(b)
	}
	x, y := luminance(a), luminance(b)
	return (math.Max(x, y) + 0.05) / (math.Min(x, y) + 0.05)
}
