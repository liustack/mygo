//go:build darwin && !ios

package ui

import (
	"testing"

	"github.com/ebitengine/purego"
)

// TestElasticAsAppKit compares the band and the spring with the functions
// NSScrollView's use, private to AppKit, which WebKit calls.
func TestElasticAsAppKit(t *testing.T) {
	lib, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_LAZY)
	if err != nil {
		t.Fatal(err)
	}
	if newElastic == nil {
		t.Error("touchpads take nothing past its ends on macOS")
	}
	var spring func(x, v, t float64) float64
	if _, err := purego.Dlsym(lib, "_NSElasticDeltaForTimeDelta"); err != nil {
		t.Skip("AppKit has no _NSElasticDeltaForTimeDelta any more")
	}
	purego.RegisterLibFunc(&spring, lib, "_NSElasticDeltaForTimeDelta")
	for _, x := range []float64{0, 5, 50, -120} {
		for _, v := range []float64{0, 300, -4000} {
			for ms := 0; ms <= 1000; ms += 16 {
				// Its speed is positive toward the end.
				at := float64(ms) / 1000
				if got, want := elasticAt(float32(x), float32(v), float32(at)), float32(spring(x, -v, at)); !within32(got, want, 0.01) {
					t.Errorf("%d ms from %v going %v: at %v, AppKit's at %v", ms, x, v, got, want)
				}
			}
		}
	}
	if _, err := purego.Dlsym(lib, "_NSHyperbolicElasticDeltaForReboundDelta"); err != nil {
		t.Skip("AppKit's band is not hyperbolic before macOS 27")
	}
	var pull func(d, c, dim float64) float64
	purego.RegisterLibFunc(&pull, lib, "_NSHyperbolicElasticDeltaForReboundDelta")
	for _, dim := range []float64{200, 600, 1400} {
		for _, d := range []float64{1, 20, 300, 5000, -300} {
			got, want := band(float32(d), float32(dim), elasticBand), float32(pull(d, elasticBand, dim))
			if !within32(got, want, 0.01) {
				t.Errorf("pulled by %v over %v: at %v, AppKit's at %v", d, dim, got, want)
			}
			if back := bandPull(got, float32(dim), elasticBand); !within32(back, float32(d), 0.1) {
				t.Errorf("pulled by %v over %v, the pull back is %v", d, dim, back)
			}
		}
	}
}
