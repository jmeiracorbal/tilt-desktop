package darwin

import "github.com/jmeiracorbal/tilt-desktop/internal/desktop/appearance/internal/profile"

// Profile returns the visual profile for this operating system.
func Profile() profile.Spec {
	return profile.Spec{
		Name: "macOS", SidebarFraction: 0.26,
		Light: profile.Palette{Background: 0xf5f5f7, Surface: 0xffffff, Header: 0xe9e9ed, Foreground: 0x202124, Muted: 0x626267, Border: 0xcacacf, Accent: 0x0065cc, OnAccent: 0xffffff, Disabled: 0x87878c},
		Dark: profile.Palette{Background: 0x242426, Surface: 0x303033, Header: 0x29292c, Foreground: 0xf5f5f7, Muted: 0xb0b0b6, Border: 0x48484c, Accent: 0x62adff, OnAccent: 0x122238, Disabled: 0x85858a},
		Text: 13, Padding: 8, InnerPadding: 7, Radius: 7, DialogRadius: 12, Icon: 16, Heading: 24, Subheading: 17,
	}
}
