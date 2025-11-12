/*
Package autodpi provides automatic DPI scale detection for Fyne applications
across different operating systems (Linux, Windows, macOS).

# Problem

Fyne has built-in DPI support, but it works differently across platforms:
  - macOS: Works perfectly (automatic Retina detection)
  - Windows: Works OK (Win32 API), but can fail in some environments
  - Linux: Does NOT work automatically - requires manual implementation

This package solves the problem by detecting system DPI settings and
automatically setting FYNE_SCALE before your app starts.

# Quick Start

The simplest way to use this package:

	package main

	import (
		"fyne.io/fyne/v2/app"
		"fyne.io/fyne/v2/widget"
		"github.com/skabbio1976/fyne-autodpi"
	)

	func main() {
		// Call this BEFORE app.New()
		autodpi.MustApply()

		// Now create your Fyne app
		myApp := app.New()
		window := myApp.NewWindow("My App")
		window.SetContent(widget.NewLabel("Hello World"))
		window.ShowAndRun()
	}

# Detection Methods

The package tries multiple detection methods in priority order:

  1. FYNE_SCALE environment variable (user override)
  2. Windows: PowerShell screen scaling
  3. Windows: Registry AppliedDPI
  4. Linux X11: xrdb -query (Xft.dpi)
  5. Linux Wayland: GDK_SCALE
  6. Linux KDE: QT_SCALE_FACTOR
  7. Default: 1.0 (let Fyne's built-in detection take over)

# Advanced Usage

For more control, use custom options:

	opts := autodpi.Options{
		Verbose:  true,  // Print detection info
		Force:    false, // Don't override existing FYNE_SCALE
		MinScale: 0.75,  // Minimum allowed scale
		MaxScale: 3.0,   // Maximum allowed scale
	}

	scale := autodpi.Apply(opts)
	fmt.Printf("Applied scale: %.2fx\n", scale)

	myApp := app.New()
	// ... rest of your app

# Detection Only

To detect without applying:

	scale := autodpi.Detect()
	fmt.Printf("Detected system scale: %.2fx\n", scale)

# Platform-Specific Notes

Linux X11:
  Check your DPI: xrdb -query | grep dpi
  Set in ~/.Xresources: Xft.dpi: 144

Linux Wayland/GNOME:
  export GDK_SCALE=2

Linux KDE:
  export QT_SCALE_FACTOR=1.5

Windows:
  Check: Settings → Display → Scale and layout

macOS:
  Works automatically (Retina detection)

# Common DPI Values

  96 DPI  = 1.0  (Standard 1080p)
  120 DPI = 1.25 (Laptops with higher DPI)
  144 DPI = 1.5  (1440p displays)
  172 DPI = 1.79 (4K displays)
  192 DPI = 2.0  (Retina-like)

# Important

Always call autodpi functions BEFORE creating your Fyne app with app.New().
Fyne reads FYNE_SCALE during app initialization and cannot be changed afterwards.
*/
package autodpi
