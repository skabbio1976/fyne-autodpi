// Package autodpi provides automatic DPI scale detection for Fyne applications
// across different operating systems (Linux, Windows, macOS).
//
// Fyne has built-in DPI support, but it works differently across platforms:
//   - macOS: Works perfectly (automatic Retina detection)
//   - Windows: Works OK (Win32 API), but can fail in some environments
//   - Linux: Does NOT work automatically - requires manual implementation
//
// This package solves the problem by detecting system DPI settings and
// automatically setting FYNE_SCALE before your app starts.
//
// Basic usage:
//
//	func main() {
//	    // Detect and apply DPI scale automatically
//	    autodpi.MustApply()
//
//	    // Now create your Fyne app
//	    myApp := app.New()
//	    window := myApp.NewWindow("My App")
//	    window.ShowAndRun()
//	}
//
// Advanced usage:
//
//	func main() {
//	    // Just detect without applying
//	    scale := autodpi.Detect()
//	    fmt.Printf("Detected scale: %.2fx\n", scale)
//
//	    // Apply with custom options
//	    autodpi.Apply(autodpi.Options{
//	        Verbose: true,
//	        Force: false,  // Don't override existing FYNE_SCALE
//	    })
//
//	    myApp := app.New()
//	    // ...
//	}
package autodpi

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const (
	// BaseDPI is the standard DPI (96 DPI = scale 1.0)
	BaseDPI = 96.0

	// FyneScaleEnv is the environment variable Fyne reads for DPI scaling
	FyneScaleEnv = "FYNE_SCALE"
)

// Options configures the behavior of Apply function
type Options struct {
	// Verbose enables logging of detection process
	Verbose bool

	// Force overrides existing FYNE_SCALE even if already set
	Force bool

	// MinScale is the minimum allowed scale factor (default: 0.5)
	MinScale float64

	// MaxScale is the maximum allowed scale factor (default: 4.0)
	MaxScale float64
}

// DefaultOptions returns the default options for DPI detection
func DefaultOptions() Options {
	return Options{
		Verbose:  false,
		Force:    false,
		MinScale: 0.5,
		MaxScale: 4.0,
	}
}

// Detect detects the system DPI scale factor without applying it.
// Returns 1.0 if no scaling is detected or on error.
//
// Detection priority (highest to lowest):
//  1. FYNE_SCALE environment variable (user override)
//  2. Windows: Registry AppliedDPI (native Go, no console window)
//  3. Windows: PowerShell screen scaling (fallback, may show console briefly)
//  4. Windows: Registry via reg.exe command (fallback)
//  5. Linux X11: xrdb -query (Xft.dpi)
//  6. Linux Wayland: GDK_SCALE
//  7. Linux KDE: QT_SCALE_FACTOR
//  8. Default: 1.0 (let Fyne's built-in detection take over)
func Detect() float64 {
	return DetectWithOptions(DefaultOptions())
}

// DetectWithOptions detects the system DPI scale factor with custom options.
func DetectWithOptions(opts Options) float64 {
	// Set default bounds if not specified
	if opts.MinScale == 0 {
		opts.MinScale = 0.5
	}
	if opts.MaxScale == 0 {
		opts.MaxScale = 4.0
	}

	// 1. Check FYNE_SCALE (highest priority - user override)
	if scaleStr := os.Getenv(FyneScaleEnv); scaleStr != "" {
		if scale, err := strconv.ParseFloat(scaleStr, 64); err == nil && isValidScale(scale, opts) {
			if opts.Verbose {
				fmt.Printf("autodpi: Using FYNE_SCALE=%.2f (user override)\n", scale)
			}
			return scale
		}
	}

	// 2. Windows: Native registry access (no console window, most reliable)
	if scale := detectWindowsRegistryNative(opts); scale > 0 {
		return scale
	}

	// 3. Windows: PowerShell screen scaling (fallback, may show console briefly)
	if scale := detectWindowsPowerShell(opts); scale > 0 {
		return scale
	}

	// 4. Windows: Registry via reg.exe command (second fallback)
	if scale := detectWindowsRegistry(opts); scale > 0 {
		return scale
	}

	// 5. Linux X11: xrdb -query (CRITICAL for Linux!)
	if scale := detectLinuxX11(opts); scale > 0 {
		return scale
	}

	// 6. Linux Wayland: GDK_SCALE
	if scale := detectLinuxGDKScale(opts); scale > 0 {
		return scale
	}

	// 7. Linux KDE: QT_SCALE_FACTOR
	if scale := detectLinuxQtScale(opts); scale > 0 {
		return scale
	}

	// 8. Default: Let Fyne's built-in detection take over
	if opts.Verbose {
		fmt.Println("autodpi: No custom DPI detected, using Fyne's built-in detection (1.0)")
	}
	return 1.0
}

// Apply detects and applies the DPI scale by setting FYNE_SCALE environment variable.
// This must be called BEFORE calling app.New() in your Fyne application.
// Returns the applied scale factor.
func Apply(opts Options) float64 {
	scale := DetectWithOptions(opts)

	// Don't override if FYNE_SCALE already set (unless Force is true)
	if !opts.Force && os.Getenv(FyneScaleEnv) != "" {
		if opts.Verbose {
			fmt.Printf("autodpi: FYNE_SCALE already set, not overriding (use Force=true to override)\n")
		}
		return scale
	}

	// Only set if scale is different from 1.0
	if scale != 1.0 {
		scaleStr := fmt.Sprintf("%.2f", scale)
		os.Setenv(FyneScaleEnv, scaleStr)
		if opts.Verbose {
			fmt.Printf("autodpi: Set FYNE_SCALE=%.2f\n", scale)
		}
	} else if opts.Verbose {
		fmt.Println("autodpi: Scale is 1.0, not setting FYNE_SCALE")
	}

	return scale
}

// MustApply is a convenience function that detects and applies DPI scale
// with default options. This is the simplest way to use this package.
//
// Usage:
//
//	func main() {
//	    autodpi.MustApply()  // Call this first!
//	    myApp := app.New()
//	    // ...
//	}
func MustApply() float64 {
	return Apply(DefaultOptions())
}

// MustApplyVerbose is like MustApply but with verbose logging enabled.
func MustApplyVerbose() float64 {
	opts := DefaultOptions()
	opts.Verbose = true
	return Apply(opts)
}

// isValidScale checks if a scale factor is within valid bounds
func isValidScale(scale float64, opts Options) bool {
	return scale >= opts.MinScale && scale <= opts.MaxScale
}

// detectWindowsPowerShell detects DPI scale using PowerShell on Windows
func detectWindowsPowerShell(opts Options) float64 {
	cmd := exec.Command("powershell", "-Command",
		"Add-Type -AssemblyName System.Windows.Forms; "+
			"[System.Windows.Forms.Screen]::PrimaryScreen.Bounds.Width / "+
			"[System.Windows.Forms.SystemInformation]::PrimaryMonitorSize.Width")

	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	scaleStr := strings.TrimSpace(string(output))
	scale, err := strconv.ParseFloat(scaleStr, 64)
	if err != nil || !isValidScale(scale, opts) {
		return 0
	}

	if opts.Verbose {
		fmt.Printf("autodpi: Detected Windows scale via PowerShell: %.2f\n", scale)
	}
	return scale
}

// detectWindowsRegistry detects DPI scale from Windows registry
func detectWindowsRegistry(opts Options) float64 {
	cmd := exec.Command("reg", "query",
		`HKCU\Control Panel\Desktop\WindowMetrics`, "/v", "AppliedDPI")

	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "AppliedDPI") {
			parts := strings.Fields(line)
			if len(parts) >= 3 {
				dpiStr := strings.TrimPrefix(parts[len(parts)-1], "0x")
				dpi, err := strconv.ParseInt(dpiStr, 16, 64)
				if err != nil || dpi <= 0 {
					continue
				}

				scale := float64(dpi) / BaseDPI
				if !isValidScale(scale, opts) {
					return 0
				}

				if opts.Verbose {
					fmt.Printf("autodpi: Detected Windows scale via Registry: %.2f (DPI: %d)\n", scale, dpi)
				}
				return scale
			}
		}
	}
	return 0
}

// detectLinuxX11 detects DPI scale from X11 xrdb settings
// This is CRITICAL for Linux - Fyne does not do this automatically!
func detectLinuxX11(opts Options) float64 {
	cmd := exec.Command("xrdb", "-query")
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "Xft.dpi:") || strings.Contains(line, "Xft.dpi\t") {
			parts := strings.Split(line, ":")
			if len(parts) >= 2 {
				dpiStr := strings.TrimSpace(parts[1])
				dpi, err := strconv.ParseFloat(dpiStr, 64)
				if err != nil || dpi <= 0 {
					continue
				}

				scale := dpi / BaseDPI
				if !isValidScale(scale, opts) {
					return 0
				}

				if opts.Verbose {
					fmt.Printf("autodpi: Detected Linux X11 scale via xrdb: %.2f (DPI: %.0f)\n", scale, dpi)
				}
				return scale
			}
		}
	}
	return 0
}

// detectLinuxGDKScale detects DPI scale from GDK_SCALE (GNOME/GTK)
func detectLinuxGDKScale(opts Options) float64 {
	scaleStr := os.Getenv("GDK_SCALE")
	if scaleStr == "" {
		return 0
	}

	scale, err := strconv.ParseFloat(scaleStr, 64)
	if err != nil || !isValidScale(scale, opts) {
		return 0
	}

	if opts.Verbose {
		fmt.Printf("autodpi: Detected Linux scale via GDK_SCALE: %.2f\n", scale)
	}
	return scale
}

// detectLinuxQtScale detects DPI scale from QT_SCALE_FACTOR (KDE/Qt)
func detectLinuxQtScale(opts Options) float64 {
	scaleStr := os.Getenv("QT_SCALE_FACTOR")
	if scaleStr == "" {
		return 0
	}

	scale, err := strconv.ParseFloat(scaleStr, 64)
	if err != nil || !isValidScale(scale, opts) {
		return 0
	}

	if opts.Verbose {
		fmt.Printf("autodpi: Detected Linux scale via QT_SCALE_FACTOR: %.2f\n", scale)
	}
	return scale
}

// GetCurrentScale returns the currently active Fyne scale factor.
// This reads from FYNE_SCALE environment variable, or returns 1.0 if not set.
func GetCurrentScale() float64 {
	if scaleStr := os.Getenv(FyneScaleEnv); scaleStr != "" {
		if scale, err := strconv.ParseFloat(scaleStr, 64); err == nil && scale > 0 {
			return scale
		}
	}
	return 1.0
}
