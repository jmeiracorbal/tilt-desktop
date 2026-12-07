// Package profile defines the data contract shared by desktop appearance profiles.
package profile

// Spec contains the platform's visual metrics and light and dark palettes.
type Spec struct {
	Name            string
	SidebarFraction float64
	Light, Dark     Palette
	Text, Padding, InnerPadding, Radius, DialogRadius, Icon, Heading, Subheading float32
}

// Palette contains the platform-specific color roles, encoded as RGB values.
type Palette struct {
	Background, Surface, Header, Foreground, Muted, Border, Accent, OnAccent, Disabled uint32
}
