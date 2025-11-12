// Detect-only example showing DPI detection without running a GUI
package main

import (
	"fmt"
	"os"
	"runtime"

	"github.com/skabbio1976/fyne-autodpi"
)

func main() {
	fmt.Println("=== Fyne AutoDPI Detection Tool ===\n")

	// System info
	fmt.Printf("Platform: %s\n", runtime.GOOS)
	fmt.Printf("Architecture: %s\n\n", runtime.GOARCH)

	// Check existing FYNE_SCALE
	if existingScale := os.Getenv("FYNE_SCALE"); existingScale != "" {
		fmt.Printf("Existing FYNE_SCALE: %s\n\n", existingScale)
	} else {
		fmt.Println("FYNE_SCALE not set\n")
	}

	// Detect with verbose output
	fmt.Println("Running detection (verbose)...")
	opts := autodpi.DefaultOptions()
	opts.Verbose = true
	scale := autodpi.DetectWithOptions(opts)

	fmt.Println("\n--- Detection Results ---")
	fmt.Printf("Detected scale factor: %.2fx\n", scale)

	// Calculate DPI
	dpi := scale * autodpi.BaseDPI
	fmt.Printf("Equivalent DPI: %.0f\n", dpi)

	// Provide recommendations
	fmt.Println("\n--- Recommendations ---")
	switch {
	case scale == 1.0:
		fmt.Println("✓ Standard DPI (96) - no scaling needed")
	case scale >= 1.0 && scale < 1.5:
		fmt.Println("↗ Moderate DPI scaling detected")
	case scale >= 1.5 && scale < 2.0:
		fmt.Println("↑ High DPI scaling detected")
	case scale >= 2.0:
		fmt.Println("⇑ Very high DPI (Retina-like) detected")
	}

	// Show how to use it
	fmt.Println("\n--- Usage ---")
	fmt.Println("To use this scale in your Fyne app:")
	fmt.Printf("  1. Call autodpi.MustApply() before app.New()\n")
	fmt.Printf("  2. Or set manually: FYNE_SCALE=%.2f ./yourapp\n", scale)

	// Platform-specific tips
	fmt.Println("\n--- Platform-Specific Info ---")
	switch runtime.GOOS {
	case "linux":
		fmt.Println("Linux detected:")
		fmt.Println("  • X11: Check 'xrdb -query | grep dpi'")
		fmt.Println("  • Wayland: Set GDK_SCALE or QT_SCALE_FACTOR")
		fmt.Println("  • Set in ~/.Xresources: Xft.dpi: 144")
	case "windows":
		fmt.Println("Windows detected:")
		fmt.Println("  • Check Display Settings → Scale and layout")
		fmt.Println("  • Registry: HKCU\\Control Panel\\Desktop\\WindowMetrics\\AppliedDPI")
	case "darwin":
		fmt.Println("macOS detected:")
		fmt.Println("  • Fyne automatically detects Retina displays")
		fmt.Println("  • No manual configuration needed")
	}

	fmt.Println()
}
