package autodpi

import (
	"os"
	"testing"
)

func TestBaseDPI(t *testing.T) {
	if BaseDPI != 96.0 {
		t.Errorf("BaseDPI = %.2f; want 96.0", BaseDPI)
	}
}

func TestDefaultOptions(t *testing.T) {
	opts := DefaultOptions()

	if opts.Verbose {
		t.Error("DefaultOptions().Verbose = true; want false")
	}
	if opts.Force {
		t.Error("DefaultOptions().Force = true; want false")
	}
	if opts.MinScale != 0.5 {
		t.Errorf("DefaultOptions().MinScale = %.2f; want 0.5", opts.MinScale)
	}
	if opts.MaxScale != 4.0 {
		t.Errorf("DefaultOptions().MaxScale = %.2f; want 4.0", opts.MaxScale)
	}
}

func TestIsValidScale(t *testing.T) {
	opts := DefaultOptions()

	tests := []struct {
		scale float64
		want  bool
	}{
		{0.0, false},
		{0.4, false},
		{0.5, true},
		{1.0, true},
		{1.5, true},
		{2.0, true},
		{4.0, true},
		{4.1, false},
		{10.0, false},
		{-1.0, false},
	}

	for _, tt := range tests {
		got := isValidScale(tt.scale, opts)
		if got != tt.want {
			t.Errorf("isValidScale(%.2f) = %v; want %v", tt.scale, got, tt.want)
		}
	}
}

func TestDetectWithFyneScaleSet(t *testing.T) {
	// Save original value
	originalScale := os.Getenv(FyneScaleEnv)
	defer os.Setenv(FyneScaleEnv, originalScale)

	// Set test value
	os.Setenv(FyneScaleEnv, "1.75")

	scale := Detect()
	if scale != 1.75 {
		t.Errorf("Detect() with FYNE_SCALE=1.75 returned %.2f; want 1.75", scale)
	}
}

func TestDetectWithInvalidFyneScale(t *testing.T) {
	originalScale := os.Getenv(FyneScaleEnv)
	defer os.Setenv(FyneScaleEnv, originalScale)

	// Set invalid value
	os.Setenv(FyneScaleEnv, "invalid")

	// Should fall back to other detection methods or 1.0
	scale := Detect()
	if scale < 0 || scale > 10 {
		t.Errorf("Detect() with invalid FYNE_SCALE returned %.2f; want reasonable value", scale)
	}
}

func TestDetectWithCustomBounds(t *testing.T) {
	originalScale := os.Getenv(FyneScaleEnv)
	defer os.Setenv(FyneScaleEnv, originalScale)

	// Set scale outside custom bounds
	os.Setenv(FyneScaleEnv, "0.3")

	opts := Options{
		MinScale: 0.5,
		MaxScale: 3.0,
	}

	// Should reject 0.3 as it's below MinScale
	scale := DetectWithOptions(opts)
	// Should fall back to default (1.0) since 0.3 is invalid
	if scale == 0.3 {
		t.Error("DetectWithOptions() accepted scale below MinScale")
	}
}

func TestApply(t *testing.T) {
	originalScale := os.Getenv(FyneScaleEnv)
	defer os.Setenv(FyneScaleEnv, originalScale)

	// Clear FYNE_SCALE
	os.Unsetenv(FyneScaleEnv)

	// Apply with detection
	opts := DefaultOptions()
	scale := Apply(opts)

	// Check that FYNE_SCALE was set (if scale != 1.0)
	if scale != 1.0 {
		envScale := os.Getenv(FyneScaleEnv)
		if envScale == "" {
			t.Error("Apply() did not set FYNE_SCALE environment variable")
		}
	}
}

func TestApplyWithForce(t *testing.T) {
	originalScale := os.Getenv(FyneScaleEnv)
	defer os.Setenv(FyneScaleEnv, originalScale)

	// Set existing value
	os.Setenv(FyneScaleEnv, "1.5")

	// Apply with Force=false (should not override)
	opts := DefaultOptions()
	opts.Force = false
	Apply(opts)

	if os.Getenv(FyneScaleEnv) != "1.5" {
		t.Error("Apply() with Force=false should not override existing FYNE_SCALE")
	}

	// Apply with Force=true (should override)
	opts.Force = true
	Apply(opts)
	// Note: This test is platform-dependent, so we just check it didn't error
}

func TestMustApply(t *testing.T) {
	originalScale := os.Getenv(FyneScaleEnv)
	defer os.Setenv(FyneScaleEnv, originalScale)

	os.Unsetenv(FyneScaleEnv)

	// Should not panic
	scale := MustApply()
	if scale < 0 || scale > 10 {
		t.Errorf("MustApply() returned unreasonable scale: %.2f", scale)
	}
}

func TestMustApplyVerbose(t *testing.T) {
	originalScale := os.Getenv(FyneScaleEnv)
	defer os.Setenv(FyneScaleEnv, originalScale)

	os.Unsetenv(FyneScaleEnv)

	// Should not panic and should print verbose output
	scale := MustApplyVerbose()
	if scale < 0 || scale > 10 {
		t.Errorf("MustApplyVerbose() returned unreasonable scale: %.2f", scale)
	}
}

func TestGetCurrentScale(t *testing.T) {
	originalScale := os.Getenv(FyneScaleEnv)
	defer os.Setenv(FyneScaleEnv, originalScale)

	// Test with no FYNE_SCALE set
	os.Unsetenv(FyneScaleEnv)
	scale := GetCurrentScale()
	if scale != 1.0 {
		t.Errorf("GetCurrentScale() with no FYNE_SCALE = %.2f; want 1.0", scale)
	}

	// Test with FYNE_SCALE set
	os.Setenv(FyneScaleEnv, "2.0")
	scale = GetCurrentScale()
	if scale != 2.0 {
		t.Errorf("GetCurrentScale() with FYNE_SCALE=2.0 = %.2f; want 2.0", scale)
	}

	// Test with invalid FYNE_SCALE
	os.Setenv(FyneScaleEnv, "invalid")
	scale = GetCurrentScale()
	if scale != 1.0 {
		t.Errorf("GetCurrentScale() with invalid FYNE_SCALE = %.2f; want 1.0", scale)
	}
}

func TestDetectLinuxGDKScale(t *testing.T) {
	originalGDK := os.Getenv("GDK_SCALE")
	defer func() {
		if originalGDK != "" {
			os.Setenv("GDK_SCALE", originalGDK)
		} else {
			os.Unsetenv("GDK_SCALE")
		}
	}()

	opts := DefaultOptions()

	// Test with valid GDK_SCALE
	os.Setenv("GDK_SCALE", "2.0")
	scale := detectLinuxGDKScale(opts)
	if scale != 2.0 {
		t.Errorf("detectLinuxGDKScale() with GDK_SCALE=2.0 = %.2f; want 2.0", scale)
	}

	// Test with invalid GDK_SCALE
	os.Setenv("GDK_SCALE", "invalid")
	scale = detectLinuxGDKScale(opts)
	if scale != 0 {
		t.Errorf("detectLinuxGDKScale() with invalid GDK_SCALE = %.2f; want 0", scale)
	}

	// Test with no GDK_SCALE
	os.Unsetenv("GDK_SCALE")
	scale = detectLinuxGDKScale(opts)
	if scale != 0 {
		t.Errorf("detectLinuxGDKScale() with no GDK_SCALE = %.2f; want 0", scale)
	}
}

func TestDetectLinuxQtScale(t *testing.T) {
	originalQt := os.Getenv("QT_SCALE_FACTOR")
	defer func() {
		if originalQt != "" {
			os.Setenv("QT_SCALE_FACTOR", originalQt)
		} else {
			os.Unsetenv("QT_SCALE_FACTOR")
		}
	}()

	opts := DefaultOptions()

	// Test with valid QT_SCALE_FACTOR
	os.Setenv("QT_SCALE_FACTOR", "1.5")
	scale := detectLinuxQtScale(opts)
	if scale != 1.5 {
		t.Errorf("detectLinuxQtScale() with QT_SCALE_FACTOR=1.5 = %.2f; want 1.5", scale)
	}

	// Test with no QT_SCALE_FACTOR
	os.Unsetenv("QT_SCALE_FACTOR")
	scale = detectLinuxQtScale(opts)
	if scale != 0 {
		t.Errorf("detectLinuxQtScale() with no QT_SCALE_FACTOR = %.2f; want 0", scale)
	}
}

// Benchmark tests
func BenchmarkDetect(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Detect()
	}
}

func BenchmarkDetectWithOptions(b *testing.B) {
	opts := DefaultOptions()
	for i := 0; i < b.N; i++ {
		DetectWithOptions(opts)
	}
}

func BenchmarkApply(b *testing.B) {
	opts := DefaultOptions()
	for i := 0; i < b.N; i++ {
		Apply(opts)
	}
}
