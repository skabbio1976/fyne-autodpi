// Basic example showing the simplest way to use autodpi
package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/skabbio1976/fyne-autodpi"
)

func main() {
	// This is all you need! Call MustApply() before app.New()
	scale := autodpi.MustApply()

	// Now create your Fyne app - it will use the detected DPI scale
	myApp := app.New()
	window := myApp.NewWindow("Basic autodpi Example")
	window.Resize(fyne.NewSize(600, 400))

	// Create UI
	title := widget.NewLabel("DPI Auto-Detection Demo")
	title.TextStyle = fyne.TextStyle{Bold: true}

	scaleLabel := widget.NewLabel(fmt.Sprintf("Detected scale: %.2fx", scale))
	instructions := widget.NewLabel(
		"This app automatically detected your system DPI settings.\n" +
			"Try running with: FYNE_SCALE=2.0 ./basic to override.",
	)
	instructions.Wrapping = fyne.TextWrapWord

	content := container.NewVBox(
		title,
		widget.NewSeparator(),
		scaleLabel,
		widget.NewSeparator(),
		instructions,
		widget.NewButton("Test Button", func() {
			fmt.Println("Button clicked!")
		}),
	)

	window.SetContent(content)
	window.ShowAndRun()
}
