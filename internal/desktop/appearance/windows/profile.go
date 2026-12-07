package windows

import "github.com/jmeiracorbal/tilt-desktop/internal/desktop/appearance/internal/profile"

// Profile returns the visual profile for this operating system.
func Profile() profile.Spec {
	return profile.Spec{
		Name: "Windows", SidebarFraction: 0.28,
		Light: profile.Palette{Background: 0xf3f3f3, Surface: 0xffffff, Header: 0xececec, Foreground: 0x1b1b1b, Muted: 0x5d5d5d, Border: 0xcecece, Accent: 0x005fb8, OnAccent: 0xffffff, Disabled: 0x858585},
		Dark: profile.Palette{Background: 0x202020, Surface: 0x2d2d2d, Header: 0x272727, Foreground: 0xf5f5f5, Muted: 0xb6b6b6, Border: 0x454545, Accent: 0x60cdff, OnAccent: 0x10232c, Disabled: 0x848484},
		Text: 14, Padding: 8, InnerPadding: 8, Radius: 4, DialogRadius: 8, Icon: 18, Heading: 26, Subheading: 18,
	}
}
