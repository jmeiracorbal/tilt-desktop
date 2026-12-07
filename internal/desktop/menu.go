package desktop

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"github.com/jmeiracorbal/tilt-desktop/internal/desktop/appearance"
)

type menuBinding struct {
	item   *fyne.MenuItem
	button *widget.Button
}

// actionMenuItem binds the menu to the same guarded command as its toolbar
// button. Destructive operations retain the existing confirmation dialogs.
func (v *view) actionMenuItem(label string, button *widget.Button) *fyne.MenuItem {
	item := fyne.NewMenuItem(label, func() {
		if !button.Disabled() {
			button.OnTapped()
		}
	})
	v.menuBindings = append(v.menuBindings, menuBinding{item: item, button: button})
	return item
}

func shortcut(item *fyne.MenuItem, key fyne.KeyName) *fyne.MenuItem {
	item.Shortcut = &desktop.CustomShortcut{KeyName: key, Modifier: fyne.KeyModifierShortcutDefault}
	return item
}

// installMenu uses Fyne's native macOS menu bar and its desktop window menus
// on Windows and Linux. Shortcut modifiers follow the target platform.
func (v *view) installMenu() {
	add := shortcut(v.actionMenuItem("Add project…", v.add), fyne.KeyN)
	refresh := shortcut(v.actionMenuItem("Refresh projects", v.refresh), fyne.KeyR)
	quit := shortcut(fyne.NewMenuItem("Quit", v.confirmClose), fyne.KeyQ)
	quit.IsQuit = true
	about := fyne.NewMenuItem("About", func() {
		dialog.ShowInformation("Tilt Desktop", "Local Kubernetes development\nDesktop appearance: "+appearance.Current().Name, v.window)
	})

	v.menu = fyne.NewMainMenu(
		fyne.NewMenu("File", add, fyne.NewMenuItemSeparator(), quit),
		fyne.NewMenu("Project",
			v.actionMenuItem("Start", v.start),
			v.actionMenuItem("Stop", v.stop),
			v.actionMenuItem("Delete…", v.delete),
			fyne.NewMenuItemSeparator(),
			v.actionMenuItem("Shared clusters…", v.shared),
		),
		fyne.NewMenu("View",
			shortcut(fyne.NewMenuItem("Environment", func() { v.tabs.SelectIndex(0) }), fyne.Key1),
			shortcut(fyne.NewMenuItem("Resources", func() { v.tabs.SelectIndex(1) }), fyne.Key2),
			shortcut(fyne.NewMenuItem("Logs", func() { v.tabs.SelectIndex(2) }), fyne.Key3),
			fyne.NewMenuItemSeparator(), refresh,
		),
		fyne.NewMenu("Help", about),
	)
	v.window.SetMainMenu(v.menu)
}

// Update visible menu availability from the same state as the corresponding
// buttons. Do not reconstruct native menus when nothing has changed.
func (v *view) syncMenu() {
	changed := false
	for _, binding := range v.menuBindings {
		disabled := binding.button.Disabled()
		if binding.item.Disabled != disabled {
			binding.item.Disabled = disabled
			changed = true
		}
	}
	if changed {
		v.menu.Refresh()
	}
}
