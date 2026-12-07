//go:build linux

package appearance

func platformProfile() Profile {
	return Profile{
		Name: "Linux", SidebarFraction: 0.3,
		light: palette{background: 0xf6f5f4, surface: 0xffffff, header: 0xe6e5e3, foreground: 0x242424, muted: 0x626262, border: 0xc8c7c5, accent: 0x185cbb, onAccent: 0xffffff, disabled: 0x858585},
		dark: palette{background: 0x242424, surface: 0x303030, header: 0x292929, foreground: 0xf6f5f4, muted: 0xb8b8b8, border: 0x494949, accent: 0x78aeed, onAccent: 0x18283c, disabled: 0x858585},
		text: 14, padding: 6, innerPadding: 9, radius: 10, dialogRadius: 14, icon: 20, heading: 24, subheading: 18,
	}
}
