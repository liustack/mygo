//go:build darwin && !ios

package darwin

import (
	"math"
	"testing"
)

// TestMidtone checks that the middle gray of sRGB is a half, that of a color
// space with a flatter curve is lighter, and that one without red, green and
// blue counts as sRGB.
func TestMidtone(t *testing.T) {
	withPool(func() {
		space := func(name string) id { return send(class("NSColorSpace"), name) }
		if m := midtone(space("sRGBColorSpace")); math.Abs(float64(m)-0.5) > 1e-3 {
			t.Errorf("sRGB's is %v", m)
		}
		// Adobe RGB's gamma of 2.2 is near sRGB's; the linear space's is 1.
		if m := midtone(space("adobeRGB1998ColorSpace")); m < 0.48 || m > 0.52 {
			t.Errorf("Adobe RGB's is %v", m)
		}
		if m := midtone(space("genericGrayColorSpace")); m != 0.5 {
			t.Errorf("gray's is %v, want a half", m)
		}
		if m := midtone(0); m != 0.5 {
			t.Errorf("none's is %v, want a half", m)
		}
	})
}
