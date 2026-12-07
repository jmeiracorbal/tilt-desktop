// Package appearance defines the desktop presentation without application logic.
package appearance

import (
	"image/color"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"github.com/jmeiracorbal/tilt-desktop/internal/desktop/appearance/darwin"
	"github.com/jmeiracorbal/tilt-desktop/internal/desktop/appearance/internal/profile"
	"github.com/jmeiracorbal/tilt-desktop/internal/desktop/appearance/linux"
	"github.com/jmeiracorbal/tilt-desktop/internal/desktop/appearance/windows"
)

// Current selects the profile using Go's compile-time target OS constant.
func Current() profile.Spec {
	switch runtime.GOOS {
	case "darwin":
		return darwin.Profile()
	case "windows":
		return windows.Profile()
	case "linux":
		return linux.Profile()
	default:
		panic("unsupported desktop operating system: " + runtime.GOOS)
	}
}

// Theme uses the selected platform profile with Fyne's shared font and icon
// resources. Fyne supplies the current appearance variant.
func Theme() fyne.Theme {
	return newTheme(Current())
}

func newTheme(p profile.Spec) fyne.Theme {
	return &desktopTheme{Theme: theme.DefaultTheme(), profile: p}
}

type desktopTheme struct {
	fyne.Theme
	profile profile.Spec
}

var _ fyne.Theme = (*desktopTheme)(nil)

func rgb(value uint32) color.NRGBA {
	return color.NRGBA{R: uint8(value >> 16), G: uint8(value >> 8), B: uint8(value), A: 255}
}

func tint(value uint32, alpha uint8) color.NRGBA {
	c := rgb(value)
	c.A = alpha
	return c
}

func (t *desktopTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	p := t.profile.Dark
	if variant == theme.VariantLight {
		p = t.profile.Light
	}
	switch name {
	case theme.ColorNameBackground:
		return rgb(p.Background)
	case theme.ColorNameButton, theme.ColorNameInputBackground, theme.ColorNameOverlayBackground, theme.ColorNameMenuBackground:
		return rgb(p.Surface)
	case theme.ColorNameHeaderBackground:
		return rgb(p.Header)
	case theme.ColorNameForeground:
		return rgb(p.Foreground)
	case theme.ColorNamePlaceHolder, theme.ColorNameScrollBar:
		return rgb(p.Muted)
	case theme.ColorNameInputBorder, theme.ColorNameSeparator, theme.ColorNameInnerWindowBorder, theme.ColorNameInnerWindowBorderInactive:
		return rgb(p.Border)
	case theme.ColorNamePrimary, theme.ColorNameHyperlink:
		return rgb(p.Accent)
	case theme.ColorNameForegroundOnPrimary:
		return rgb(p.OnAccent)
	case theme.ColorNameFocus:
		return tint(p.Accent, 92)
	case theme.ColorNameSelection:
		return tint(p.Accent, 48)
	case theme.ColorNameHover:
		return tint(p.Foreground, 13)
	case theme.ColorNamePressed:
		return tint(p.Foreground, 30)
	case theme.ColorNameDisabled:
		return rgb(p.Disabled)
	case theme.ColorNameDisabledButton, theme.ColorNameScrollBarBackground:
		return rgb(p.Header)
	case theme.ColorNameError:
		return semanticColor(variant, 0xb42318, 0xff8c82)
	case theme.ColorNameSuccess:
		return semanticColor(variant, 0x18723b, 0x6edb9a)
	case theme.ColorNameWarning:
		return semanticColor(variant, 0x8a4b08, 0xffcb71)
	case theme.ColorNameForegroundOnError, theme.ColorNameForegroundOnSuccess, theme.ColorNameForegroundOnWarning:
		return semanticColor(variant, 0xffffff, 0x181818)
	default:
		// Non-overridden Fyne roles, fonts and icons are intentionally shared.
		return t.Theme.Color(name, variant)
	}
}

func semanticColor(variant fyne.ThemeVariant, light, dark uint32) color.Color {
	if variant == theme.VariantLight {
		return rgb(light)
	}
	return rgb(dark)
}

func (t *desktopTheme) Size(name fyne.ThemeSizeName) float32 {
	p := t.profile
	switch name {
	case theme.SizeNameText:
		return p.Text
	case theme.SizeNamePadding:
		return p.Padding
	case theme.SizeNameInnerPadding:
		return p.InnerPadding
	case theme.SizeNameButtonRadius, theme.SizeNameInputRadius, theme.SizeNameSelectionRadius,
		theme.SizeNameCardRadius, theme.SizeNameMenuRadius, theme.SizeNamePopupRadius:
		return p.Radius
	case theme.SizeNameDialogRadius:
		return p.DialogRadius
	case theme.SizeNameInlineIcon:
		return p.Icon
	case theme.SizeNameHeadingText:
		return p.Heading
	case theme.SizeNameSubHeadingText:
		return p.Subheading
	case theme.SizeNameScrollBar:
		return 10
	case theme.SizeNameSeparatorThickness:
		return 1
	default:
		return t.Theme.Size(name)
	}
}
