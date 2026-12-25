package scene

import (
	"math"
	"testing"
)

// TestTextIn checks that text blended in sRGB with the coverage TextIn's
// parameters give looks as blended in the color space of a display of
// another curve, as those of monitors that report their own: black on white,
// and white on black.
func TestTextIn(t *testing.T) {
	encode := func(v float64) float64 {
		if v <= 0.0031308 {
			return 12.92 * v
		}
		return 1.055*math.Pow(v, 1/2.4) - 0.055
	}
	for _, gamma := range []float64{1.8, 1.96, 2.1} {
		show := func(v float64) float64 { return encode(math.Pow(v, gamma)) }
		p := TextIn(float32(show(0.5)))
		for _, a := range []float32{0.1, 0.25, 0.5, 0.75, 0.9} {
			black := 1 - float64(TextCoverage(a, [3]float32{}, p.Contrast, 0, p.GammaRatios))
			if want := show(1 - float64(a)); math.Abs(black-want) > 0.025 {
				t.Errorf("gamma %v: black text over %v of a pixel shows %.3f, want %.3f", gamma, a, black, want)
			}
			white := float64(TextCoverage(a, [3]float32{1, 1, 1}, p.Contrast, 0, p.GammaRatios))
			if want := show(float64(a)); math.Abs(white-want) > 0.025 {
				t.Errorf("gamma %v: white text over %v of a pixel shows %.3f, want %.3f", gamma, a, white, want)
			}
		}
	}
	if p := TextIn(0.5); p != (TextParams{}) {
		t.Errorf("on a display of sRGB's curve, %+v", p)
	}
}
