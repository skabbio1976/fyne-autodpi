// Advanced example showing custom options and verbose logging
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
	fmt.Println("=== Fyne AutoDPI Advanced Example ===\n")

	// First, detect without applying to see what we get
	scale := autodpi.Detect()
	fmt.Printf("Initial detection: %.2fx\n\n", scale)

	// Now apply with custom options
	opts := autodpi.Options{
		Verbose:  true,  // Enable verbose logging
		Force:    false, // Don't override if FYNE_SCALE already set
		MinScale: 0.75,  // Custom minimum scale
		MaxScale: 3.0,   // Custom maximum scale
	}

	appliedScale := autodpi.Apply(opts)
	fmt.Printf("\nApplied scale: %.2fx\n\n", appliedScale)

	// Create Fyne app
	myApp := app.New()
	window := myApp.NewWindow("Advanced autodpi Example")
	window.Resize(fyne.NewSize(700, 500))

	// Create UI with more details
	title := widget.NewLabel("Advanced DPI Detection")
	title.TextStyle = fyne.TextStyle{Bold: true}

	detectedLabel := widget.NewLabel(fmt.Sprintf("Detected scale: %.2fx", scale))
	appliedLabel := widget.NewLabel(fmt.Sprintf("Applied scale: %.2fx", appliedScale))
	currentLabel := widget.NewLabel(fmt.Sprintf("Current FYNE_SCALE: %.2fx", autodpi.GetCurrentScale()))

	infoBox := widget.NewMultiLineEntry()
	infoBox.SetText(
		"Detection Priority:\n" +
			"1. FYNE_SCALE env var (user override)\n" +
			"2. Windows: Registry (native, no console)\n" +
			"3. Windows: PowerShell (fallback)\n" +
			"4. Windows: reg.exe command (fallback)\n" +
			"5. Linux X11: xrdb Xft.dpi\n" +
			"6. Linux Wayland: GDK_SCALE\n" +
			"7. Linux KDE: QT_SCALE_FACTOR\n" +
			"8. Default: 1.0\n\n" +
			"Custom options used:\n" +
			fmt.Sprintf("  Verbose: %v\n", opts.Verbose) +
			fmt.Sprintf("  Force: %v\n", opts.Force) +
			fmt.Sprintf("  MinScale: %.2f\n", opts.MinScale) +
			fmt.Sprintf("  MaxScale: %.2f\n", opts.MaxScale),
	)
	infoBox.Disable()

	testButton := widget.NewButton("Run Detection Again", func() {
		newScale := autodpi.DetectWithOptions(opts)
		fmt.Printf("\nRe-detection result: %.2fx\n", newScale)
		currentLabel.SetText(fmt.Sprintf("Current FYNE_SCALE: %.2fx", autodpi.GetCurrentScale()))
	})

	content := container.NewVBox(
		title,
		widget.NewSeparator(),
		detectedLabel,
		appliedLabel,
		currentLabel,
		widget.NewSeparator(),
		infoBox,
		testButton,
	)

	window.SetContent(content)
	window.ShowAndRun()
}
