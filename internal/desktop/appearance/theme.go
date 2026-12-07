// Package appearance defines the desktop presentation without application logic.
package appearance

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Profile describes the platform's visual metrics and its light and dark palettes.
type Profile struct {
	Name string
	SidebarFraction float64
	light, dark palette
	text, padding, innerPadding, radius, dialogRadius, icon, heading, subheading float32
}

type palette struct {
	background, surface, header, foreground, muted, border, accent, onAccent, disabled uint32
}

// Current is selected at compile time for the supported desktop operating system.
func Current() Profile { return platformProfile() }

// Theme uses the platform palette and geometry with Fyne's shared font and
// icon resources. The variant is supplied by Fyne's appearance settings.
func (p Profile) Theme() fyne.Theme {
	return &desktopTheme{Theme: theme.DefaultTheme(), profile: p}
}

type desktopTheme struct {
	fyne.Theme
	profile Profile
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
	p := t.profile.dark
	if variant == theme.VariantLight {
		p = t.profile.light
	}
	switch name {
	case theme.ColorNameBackground:
		return rgb(p.background)
	case theme.ColorNameButton, theme.ColorNameInputBackground, theme.ColorNameOverlayBackground, theme.ColorNameMenuBackground:
		return rgb(p.surface)
	case theme.ColorNameHeaderBackground:
		return rgb(p.header)
	case theme.ColorNameForeground:
		return rgb(p.foreground)
	case theme.ColorNamePlaceHolder, theme.ColorNameScrollBar:
		return rgb(p.muted)
	case theme.ColorNameInputBorder, theme.ColorNameSeparator, theme.ColorNameInnerWindowBorder, theme.ColorNameInnerWindowBorderInactive:
		return rgb(p.border)
	case theme.ColorNamePrimary, theme.ColorNameHyperlink:
		return rgb(p.accent)
	case theme.ColorNameForegroundOnPrimary:
		return rgb(p.onAccent)
	case theme.ColorNameFocus:
		return tint(p.accent, 92)
	case theme.ColorNameSelection:
		return tint(p.accent, 48)
	case theme.ColorNameHover:
		return tint(p.foreground, 13)
	case theme.ColorNamePressed:
		return tint(p.foreground, 30)
	case theme.ColorNameDisabled:
		return rgb(p.disabled)
	case theme.ColorNameDisabledButton, theme.ColorNameScrollBarBackground:
		return rgb(p.header)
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
		return p.text
	case theme.SizeNamePadding:
		return p.padding
	case theme.SizeNameInnerPadding:
		return p.innerPadding
	case theme.SizeNameButtonRadius, theme.SizeNameInputRadius, theme.SizeNameSelectionRadius,
		theme.SizeNameCardRadius, theme.SizeNameMenuRadius, theme.SizeNamePopupRadius:
		return p.radius
	case theme.SizeNameDialogRadius:
		return p.dialogRadius
	case theme.SizeNameInlineIcon:
		return p.icon
	case theme.SizeNameHeadingText:
		return p.heading
	case theme.SizeNameSubHeadingText:
		return p.subheading
	case theme.SizeNameScrollBar:
		return 10
	case theme.SizeNameSeparatorThickness:
		return 1
	default:
		return t.Theme.Size(name)
	}
}
