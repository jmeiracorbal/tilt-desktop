package linux

import "github.com/jmeiracorbal/tilt-desktop/internal/desktop/appearance/internal/profile"

// Profile returns the visual profile for this operating system.
func Profile() profile.Spec {
	return profile.Spec{
		Name: "Linux", SidebarFraction: 0.3,
		Light: profile.Palette{Background: 0xf6f5f4, Surface: 0xffffff, Header: 0xe6e5e3, Foreground: 0x242424, Muted: 0x626262, Border: 0xc8c7c5, Accent: 0x185cbb, OnAccent: 0xffffff, Disabled: 0x858585},
		Dark: profile.Palette{Background: 0x242424, Surface: 0x303030, Header: 0x292929, Foreground: 0xf6f5f4, Muted: 0xb8b8b8, Border: 0x494949, Accent: 0x78aeed, OnAccent: 0x18283c, Disabled: 0x858585},
		Text: 14, Padding: 6, InnerPadding: 9, Radius: 10, DialogRadius: 14, Icon: 20, Heading: 24, Subheading: 18,
	}
}
