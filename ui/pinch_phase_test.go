package ui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
)

// A touchpad's pinch tells where it is in the gesture: it begins and ends
// growing by nothing, which a picture settling back within its bounds hears.
func TestPinchPhases(t *testing.T) {
	var got []ScrollPhase
	var scales []float32
	tt := NewTester(func() {
		Box().Style(style.Width(200), style.Height(200)).OnPinch(func(p Pinch) {
			got = append(got, p.Phase)
			scales = append(scales, p.Scale)
		})
	}, 200, 200)
	at := Point{X: 100, Y: 100}
	tt.PinchPhase(at, 1, ScrollBegan)
	tt.PinchPhase(at, 1.2, ScrollMoved)
	tt.PinchPhase(at, 1, ScrollEnded)
	tt.Pinch(at, 1) // nothing, and no gesture
	if want := []ScrollPhase{ScrollBegan, ScrollMoved, ScrollEnded}; !slices.Equal(got, want) {
		t.Fatalf("the pinch heard %v, want %v", got, want)
	}
	if scales[1] != 1.2 {
		t.Errorf("it grew by %v", scales[1])
	}
}
