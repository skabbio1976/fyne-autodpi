//go:build windows

package autodpi

import (
	"fmt"

	"golang.org/x/sys/windows/registry"
)

// detectWindowsRegistryNative detects DPI scale from Windows registry using native Go API
// This is the primary method for Windows as it doesn't create console windows
func detectWindowsRegistryNative(opts Options) float64 {
	// Try to read AppliedDPI from registry
	k, err := registry.OpenKey(registry.CURRENT_USER, `Control Panel\Desktop\WindowMetrics`, registry.QUERY_VALUE)
	if err != nil {
		return 0
	}
	defer k.Close()

	val, _, err := k.GetIntegerValue("AppliedDPI")
	if err != nil {
		return 0
	}

	if val <= 0 {
		return 0
	}

	scale := float64(val) / BaseDPI

	// Validate scale is within reasonable bounds
	if !isValidScale(scale, opts) {
		return 0
	}

	if opts.Verbose {
		fmt.Printf("autodpi: Detected Windows scale via Registry (native): %.2f (DPI: %d)\n", scale, val)
	}

	return scale
}
