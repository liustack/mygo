package ui

import (
	"image"
	"math"
	"testing"

	"github.com/egoist/mygo/style"
)

// blob is a path with round and slanted edges, in a canvas 128 across.
func blob(k, x, y, turn float32) *Path {
	sin, cos := math.Sincos(float64(turn) * math.Pi / 180)
	at := func(px, py float32) (float32, float32) {
		dx, dy := float64(px-64), float64(py-64)
		return (float32(dx*cos-dy*sin)+64)*k + x, (float32(dx*sin+dy*cos)+64)*k + y
	}
	p := &Path{}
	mx, my := at(14, 60)
	p.MoveTo(mx, my)
	curve := func(ax, ay, bx, by, cx, cy float32) {
		x1, y1 := at(ax, ay)
		x2, y2 := at(bx, by)
		x3, y3 := at(cx, cy)
		p.CubeTo(x1, y1, x2, y2, x3, y3)
	}
	curve(14, 30, 50, 12, 80, 20)
	curve(110, 28, 120, 60, 112, 80)
	curve(100, 112, 60, 118, 40, 104)
	curve(24, 94, 14, 80, 14, 60)
	return p.Close()
}

func paintedPath(t *testing.T, draw func(p *Painter)) *image.RGBA {
	t.Helper()
	tt := NewTester(func() {
		Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.RGB(255, 255, 255))).
			Draw(func(p *Painter, _ Rect) { draw(p) })
	}, 200, 200)
	tt.SetScale(2)
	tt.Frame()
	return tt.Image()
}

// farthest returns the largest and the mean difference of the pixels that
// either image drew on.
func farthest(a, b *image.RGBA) (most int, mean float64) {
	sum, n := 0, 0
	for i := 0; i < len(a.Pix); i += 4 {
		x, y := int(a.Pix[i]), int(b.Pix[i])
		if x == 255 && y == 255 {
			continue
		}
		d := max(x-y, y-x)
		most, sum, n = max(most, d), sum+d, n+1
	}
	return most, float64(sum) / float64(max(n, 1))
}

// TestPathScaledSharp checks that a path a transform scales draws as the
// same path made that size: its mask is of the pixels it shows at, not one
// of another size that the renderer stretches or shrinks.
func TestPathScaledSharp(t *testing.T) {
	black := style.RGB(0, 0, 0)
	fade := LinearGradient{From: black, To: style.RGB(90, 0, 0), Angle: 180}
	for _, k := range []float32{0.14, 0.28, 0.7, 1.5} {
		for name, draw := range map[string]func(p *Painter, path *Path, k float32){
			"fill":     func(p *Painter, path *Path, _ float32) { p.FillPath(path, black) },
			"gradient": func(p *Painter, path *Path, _ float32) { p.FillPathGradient(path, fade) },
			"stroke":   func(p *Painter, path *Path, k float32) { p.StrokePath(path, 9*k, black) },
		} {
			got := paintedPath(t, func(p *Painter) {
				p.Transform(Matrix{A: k, D: k, X: 3.25, Y: 5.5}, func() { draw(p, blob(1, 0, 0, 0), 1) })
			})
			want := paintedPath(t, func(p *Painter) { draw(p, blob(k, 3.25, 5.5, 0), k) })
			if most, mean := farthest(got, want); most > 24 || mean > 1 {
				t.Errorf("%s at %v: pixels differ by up to %d, %.1f on average", name, k, most, mean)
			}
		}
	}
}

// TestPathTurnedSmooth checks that a path turned and shrunk keeps smooth
// edges: near those of the same path made that way. The smaller it is, the
// more of its pixels are edges, between which a turned mask is sampled.
func TestPathTurnedSmooth(t *testing.T) {
	black := style.RGB(0, 0, 0)
	for k, most := range map[float32]float64{0.14: 3.5, 0.28: 1.7, 0.7: 1, 1.5: 1} {
		got := paintedPath(t, func(p *Painter) {
			p.Transform(Matrix{A: k, D: k, X: 3, Y: 5}, func() {
				p.Transform(Rotation(14).Around(64, 64), func() { p.FillPath(blob(1, 0, 0, 0), black) })
			})
		})
		want := paintedPath(t, func(p *Painter) { p.FillPath(blob(k, 3, 5, 14), black) })
		if _, mean := farthest(got, want); mean > most {
			t.Errorf("at %v: pixels differ by %.1f on average, want %v at most", k, mean, most)
		}
	}
}
