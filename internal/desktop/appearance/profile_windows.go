//go:build windows

package appearance

func platformProfile() Profile {
	return Profile{
		Name: "Windows", SidebarFraction: 0.28,
		light: palette{background: 0xf3f3f3, surface: 0xffffff, header: 0xececec, foreground: 0x1b1b1b, muted: 0x5d5d5d, border: 0xcecece, accent: 0x005fb8, onAccent: 0xffffff, disabled: 0x858585},
		dark: palette{background: 0x202020, surface: 0x2d2d2d, header: 0x272727, foreground: 0xf5f5f5, muted: 0xb6b6b6, border: 0x454545, accent: 0x60cdff, onAccent: 0x10232c, disabled: 0x848484},
		text: 14, padding: 8, innerPadding: 8, radius: 4, dialogRadius: 8, icon: 18, heading: 26, subheading: 18,
	}
}
