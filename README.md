# fyne-autodpi

Automatic DPI scale detection for [Fyne](https://fyne.io/) applications across all platforms (Linux, Windows, macOS).

## The Problem

Fyne has built-in DPI support, but it works differently across platforms:

- ✅ **macOS**: Works perfectly (automatic Retina detection)
- ⚠️ **Windows**: Works OK with Win32 API, but can fail in some environments
- ❌ **Linux**: Does **NOT** work automatically - requires manual implementation

This package solves the problem by automatically detecting system DPI settings and setting `FYNE_SCALE` before your app starts.

## Features

- 🔍 **Automatic DPI detection** on all platforms
- 🐧 **Linux X11 support** via `xrdb` (the missing piece!)
- 🪟 **Windows native registry** detection (no console window flash!)
- 🪟 **Windows fallback** methods (PowerShell + reg.exe command)
- 🍎 **macOS compatible** (respects Fyne's built-in Retina detection)
- ⚙️ **Customizable options** (verbose logging, scale bounds, force override)
- 🎯 **Simple API** - one function call to fix all DPI issues
- ✅ **Well tested** with comprehensive unit tests

## Installation

```bash
go get github.com/skabbio1976/fyne-autodpi
```

## Quick Start

The simplest way to use this package:

```go
package main

import (
    "fyne.io/fyne/v2/app"
    "fyne.io/fyne/v2/container"
    "fyne.io/fyne/v2/widget"
    "github.com/skabbio1976/fyne-autodpi"
)

func main() {
    // Call this BEFORE app.New() - that's it!
    autodpi.MustApply()

    // Now create your Fyne app normally
    myApp := app.New()
    window := myApp.NewWindow("My App")
    window.SetContent(widget.NewLabel("Hello World"))
    window.ShowAndRun()
}
```

## Usage

### Basic Usage

```go
func main() {
    // Automatic detection and application
    autodpi.MustApply()

    myApp := app.New()
    // ... rest of your app
}
```

### With Verbose Logging

```go
func main() {
    // See what's being detected
    autodpi.MustApplyVerbose()

    myApp := app.New()
    // ... rest of your app
}
```

### Advanced Usage

```go
func main() {
    // Custom options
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
}
```

### Detection Only (No Application)

```go
func main() {
    // Just detect without setting FYNE_SCALE
    scale := autodpi.Detect()
    fmt.Printf("Detected system scale: %.2fx\n", scale)

    // Decide what to do with it...
    if scale > 1.5 {
        // Custom logic
    }
}
```

### Check Current Scale

```go
// Get the currently active Fyne scale
currentScale := autodpi.GetCurrentScale()
fmt.Printf("Current FYNE_SCALE: %.2fx\n", currentScale)
```

## How It Works

### Detection Priority (highest to lowest)

1. **FYNE_SCALE** environment variable (user override)
2. **Windows**: Native Registry `AppliedDPI` (no console window!)
3. **Windows**: PowerShell screen scaling (fallback, may show console briefly)
4. **Windows**: Registry via `reg.exe` command (second fallback)
5. **Linux X11**: `xrdb -query` for `Xft.dpi` (CRITICAL!)
6. **Linux Wayland**: `GDK_SCALE` environment variable
7. **Linux KDE**: `QT_SCALE_FACTOR` environment variable
8. **Default**: 1.0 (let Fyne's built-in detection take over)

### Platform-Specific Behavior

#### Linux

**The problem**: Fyne does not read X11 DPI settings automatically.

**The solution**: This package reads from:
- `xrdb -query` for `Xft.dpi` (X11)
- `GDK_SCALE` environment variable (GNOME/Wayland)
- `QT_SCALE_FACTOR` environment variable (KDE/Qt)

#### Windows

**The problem**: Fyne's Win32 API detection can fail in some environments.

**The solution**: This package provides fallback methods:
- PowerShell screen scaling calculation (most accurate)
- Registry `AppliedDPI` value (backup method)

#### macOS

**No problem**: Fyne automatically detects Retina displays via `NSScreen.backingScaleFactor`.

This package respects Fyne's built-in detection and won't interfere.

## Common DPI Values

| DPI | Scale | Use Case                  |
|-----|-------|---------------------------|
| 96  | 1.0   | Standard 1080p displays   |
| 120 | 1.25  | Laptops with higher DPI   |
| 144 | 1.5   | 1440p displays            |
| 172 | 1.79  | 4K displays               |
| 192 | 2.0   | Retina-like displays      |

## Examples

See the [examples](examples/) directory for complete examples:

- **[basic](examples/basic/)** - Simplest usage with `MustApply()`
- **[advanced](examples/advanced/)** - Custom options and verbose logging
- **[detect-only](examples/detect-only/)** - CLI tool for DPI detection

### Running Examples

```bash
# Basic example
cd examples/basic
go run main.go

# Advanced example with logging
cd examples/advanced
go run main.go

# Detection tool (no GUI)
cd examples/detect-only
go run main.go
```

## Testing

Run the test suite:

```bash
go test -v
```

Run benchmarks:

```bash
go test -bench=.
```

## Platform-Specific Setup

### Linux (X11)

Check your current DPI:

```bash
xrdb -query | grep dpi
# Output: Xft.dpi:    144
```

Set DPI in `~/.Xresources`:

```
Xft.dpi: 144
```

Apply changes:

```bash
xrdb -merge ~/.Xresources
```

### Linux (Wayland/GNOME)

```bash
# Set scaling factor
gsettings set org.gnome.desktop.interface scaling-factor 2

# Or use environment variable
export GDK_SCALE=2
```

### Linux (KDE)

Use System Settings → Display → Scale Display, or:

```bash
export QT_SCALE_FACTOR=1.5
```

### Windows

Check: Settings → System → Display → Scale and layout

- 100% = 1.0
- 125% = 1.25
- 150% = 1.5
- 175% = 1.75
- 200% = 2.0

### macOS

No configuration needed - works automatically!

## Troubleshooting

### App is still too small

1. Verify detection is running:
   ```go
   autodpi.MustApplyVerbose()  // Check console output
   ```

2. Check system DPI:
   ```bash
   # Linux
   xrdb -query | grep dpi

   # Windows (PowerShell)
   Get-ItemProperty "HKCU:\Control Panel\Desktop\WindowMetrics" -Name AppliedDPI
   ```

3. Force a specific scale:
   ```bash
   FYNE_SCALE=2.0 ./myapp
   ```

### Detection not working

1. Make sure you call `autodpi.MustApply()` **BEFORE** `app.New()`
2. Enable verbose logging to see what's detected
3. Check platform-specific tools are available:
   - Linux: `xrdb` command
   - Windows: `powershell` and `reg` commands

### Windows: Blurry app

Add a manifest file for DPI awareness. See the [original guide](fyne_auto_dpi_guide.md) for details.

## API Reference

### Functions

#### `Detect() float64`
Detects system DPI scale without applying it. Returns 1.0 if no scaling detected.

#### `DetectWithOptions(opts Options) float64`
Detects system DPI scale with custom options.

#### `Apply(opts Options) float64`
Detects and applies DPI scale by setting FYNE_SCALE. Returns applied scale.

#### `MustApply() float64`
Convenience function with default options. This is what you want 99% of the time.

#### `MustApplyVerbose() float64`
Like MustApply but with verbose logging enabled.

#### `GetCurrentScale() float64`
Returns the currently active Fyne scale factor from FYNE_SCALE env var.

### Types

#### `Options struct`
```go
type Options struct {
    Verbose  bool    // Enable logging
    Force    bool    // Override existing FYNE_SCALE
    MinScale float64 // Minimum allowed scale (default: 0.5)
    MaxScale float64 // Maximum allowed scale (default: 4.0)
}
```

#### `DefaultOptions() Options`
Returns default options.

### Constants

#### `BaseDPI = 96.0`
Standard DPI used for scale calculations.

#### `FyneScaleEnv = "FYNE_SCALE"`
Environment variable name used by Fyne.

## Best Practices

1. ✅ **Always call before app.New()** - This is critical!
   ```go
   autodpi.MustApply()  // First!
   myApp := app.New()   // Then this
   ```

2. ✅ **Respect user overrides** - Don't use `Force: true` unless necessary
   ```go
   // Good - respects existing FYNE_SCALE
   autodpi.MustApply()
   ```

3. ✅ **Use verbose mode during development**
   ```go
   autodpi.MustApplyVerbose()  // See what's detected
   ```

4. ✅ **Test on all target platforms** - Behavior varies significantly

5. ✅ **Provide manual override option**
   ```bash
   FYNE_SCALE=2.0 ./myapp  # Let users override if needed
   ```

## Why This Package?

Many developers struggle with DPI scaling in Fyne apps, especially on Linux. The problem is well-documented but the solution is scattered across forums and documentation.

This package consolidates all the platform-specific detection methods into one simple, tested, and maintained library.

### What Fyne does automatically:
- Reads `FYNE_SCALE` environment variable ✅
- macOS: Retina detection via `NSScreen.backingScaleFactor` ✅
- Windows: DPI detection via `GetDpiForWindow()` Win32 API ⚠️
- Linux: **Nothing** ❌

### What YOU must do:
- Linux: Read from system DPI settings ← **This package does this!**
- Windows: Provide fallback methods ← **This package does this!**
- All platforms: Set `FYNE_SCALE` before `app.New()` ← **This package does this!**

## Contributing

Contributions welcome! Please:

1. Fork the repository
2. Create a feature branch
3. Add tests for new functionality
4. Ensure all tests pass: `go test -v`
5. Submit a pull request

## License

MIT License - see [LICENSE](LICENSE) file for details.

## References

- [Fyne Scaling Documentation](https://developer.fyne.io/architecture/scaling)
- [Windows DPI Awareness](https://learn.microsoft.com/en-us/windows/win32/hidpi/high-dpi-desktop-application-development-on-windows)
- [X11 Xft.dpi](https://wiki.archlinux.org/title/HiDPI#X_Resources)
- [Wayland HiDPI](https://wiki.archlinux.org/title/HiDPI#Wayland)

## Credits

Based on research and solutions compiled from the Fyne community and DPI scaling best practices across different platforms.

---

**Pro tip**: Just add `autodpi.MustApply()` as the first line in your `main()` function and forget about DPI scaling issues forever!
