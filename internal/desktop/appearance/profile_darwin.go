//go:build darwin

package appearance

func platformProfile() Profile {
	return Profile{
		Name: "macOS", SidebarFraction: 0.26,
		light: palette{background: 0xf5f5f7, surface: 0xffffff, header: 0xe9e9ed, foreground: 0x202124, muted: 0x626267, border: 0xcacacf, accent: 0x0065cc, onAccent: 0xffffff, disabled: 0x87878c},
		dark: palette{background: 0x242426, surface: 0x303033, header: 0x29292c, foreground: 0xf5f5f7, muted: 0xb0b0b6, border: 0x48484c, accent: 0x62adff, onAccent: 0x122238, disabled: 0x85858a},
		text: 13, padding: 8, innerPadding: 7, radius: 7, dialogRadius: 12, icon: 16, heading: 24, subheading: 17,
	}
}
