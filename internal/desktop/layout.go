package desktop

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/jmeiracorbal/tilt-desktop/internal/desktop/appearance"
)

// content builds a single workspace with a project sidebar and an independent
// environment page. Only the platform profile controls the visual proportions.
func (v *view) content() fyne.CanvasObject {
	v.add.Importance = widget.HighImportance
	v.start.Importance = widget.HighImportance
	v.delete.Importance = widget.DangerImportance
	v.refresh.Importance = widget.LowImportance
	v.shared.Importance = widget.LowImportance
	v.shared.Alignment = widget.ButtonAlignLeading

	projectHeading := widget.NewLabelWithStyle("Projects", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	sectionHeading := container.NewBorder(nil, nil, nil, v.refresh, projectHeading)
	sidebarHeader := container.NewVBox(sectionHeading, v.add, widget.NewSeparator())
	sidebarFooter := container.NewVBox(widget.NewSeparator(), v.shared)
	sidebar := container.NewBorder(sidebarHeader, sidebarFooter, nil, nil, v.projects)

	actions := container.NewHBox(v.start, v.stop, layout.NewSpacer(), v.delete)
	projectHeader := container.NewVBox(v.title, v.metadata, actions, widget.NewSeparator())
	projectHeader.Hide()

	setup := container.NewTabItemWithIcon("Environment", theme.SettingsIcon(), v.environment.content())
	resources := container.NewTabItemWithIcon("Resources", theme.ListIcon(), v.resourceList)
	logs := container.NewTabItemWithIcon("Logs", theme.FileTextIcon(), container.NewScroll(v.logs))
	v.tabs = container.NewAppTabs(setup, resources, logs)
	mainContent := container.NewBorder(projectHeader, nil, nil, nil, v.tabs)
	v.tabs.OnSelected = func(tab *container.TabItem) {
		if tab == setup {
			projectHeader.Hide()
		} else {
			projectHeader.Show()
		}
		mainContent.Refresh()
	}
	v.tabs.Select(setup)
	split := container.NewHSplit(container.NewPadded(sidebar), container.NewPadded(mainContent))
	split.Offset = appearance.Current().SidebarFraction
	footer := container.NewVBox(widget.NewSeparator(), container.NewPadded(v.notice))
	return container.NewBorder(nil, footer, nil, nil, split)
}
