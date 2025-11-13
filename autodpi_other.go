//go:build !windows

package autodpi

// detectWindowsRegistryNative is a no-op on non-Windows platforms
func detectWindowsRegistryNative(opts Options) float64 {
	return 0
}
