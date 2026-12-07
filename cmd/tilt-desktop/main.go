package main

import (
	_ "embed"
	"errors"
	"fmt"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/jmeiracorbal/tilt-desktop/internal/application"
	"github.com/jmeiracorbal/tilt-desktop/internal/desktop"
	"github.com/jmeiracorbal/tilt-desktop/internal/desktop/appearance"
	"github.com/jmeiracorbal/tilt-desktop/internal/environment"
)

//go:embed Icon.png
var appIcon []byte

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() (err error) {
	gui := app.NewWithID("dev.tilt-desktop")
	gui.Settings().SetTheme(appearance.Current().Theme())
	gui.SetIcon(fyne.NewStaticResource("Icon.png", appIcon))
	if err := environment.ConfigureProcessPath(); err != nil {
		return showStartupError(gui, fmt.Errorf("configure executable PATH: %w", err))
	}
	backend, err := application.NewLocalManager()
	if err != nil {
		return showStartupError(gui, fmt.Errorf("initialize Tilt Desktop: %w", err))
	}
	defer func() { err = errors.Join(err, backend.Close()) }()
	window, err := desktop.NewWindow(gui, backend, environment.NewChecker().Check)
	if err != nil {
		return showStartupError(gui, fmt.Errorf("create Tilt Desktop window: %w", err))
	}
	window.ShowAndRun()
	return nil
}

// Report initialization failures in the desktop session before exiting,
// including failures opening the persistent catalog or acquiring its lock.
func showStartupError(gui fyne.App, err error) error {
	window := gui.NewWindow("Tilt Desktop - startup error")
	message := widget.NewLabel(err.Error())
	message.Wrapping = fyne.TextWrapWord
	window.SetContent(container.NewBorder(
		widget.NewLabelWithStyle("Tilt Desktop could not start", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewButton("Quit", window.Close),
		nil, nil, container.NewVScroll(message),
	))
	window.Resize(fyne.NewSize(640, 280))
	window.ShowAndRun()
	return err
}
