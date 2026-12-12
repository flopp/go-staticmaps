package sm

import (
	"image/color"
	"math"
	"testing"

	"github.com/golang/geo/s2"
)

func TestRenderEverything(t *testing.T) {
	width := 640
	height := 480

	ctx := NewContext()
	ctx.SetSize(width, height)
	ctx.SetTileProvider(NewTileProviderNone())
	ctx.SetBackground(color.RGBA{255, 255, 255, 255})

	coords1 := s2.LatLngFromDegrees(48.123, 7.0)
	coords2 := s2.LatLngFromDegrees(48.987, 8.0)
	coords3 := s2.LatLngFromDegrees(47.987, 7.5)
	coords4 := s2.LatLngFromDegrees(48.123, 9.0)

	p := make([]s2.LatLng, 0, 3)
	p = append(p, coords1)
	p = append(p, coords2)
	p = append(p, coords3)
	path := NewPath(p, color.RGBA{0, 0, 255, 255}, 4.0)

	a := make([]s2.LatLng, 0, 3)
	a = append(a, coords1)
	a = append(a, coords3)
	a = append(a, coords4)
	area := NewArea(a, color.RGBA{255, 0, 0, 255}, color.RGBA{255, 255, 0, 50}, 3.0)

	marker := NewMarker(coords1, color.RGBA{255, 0, 0, 255}, 16.0)
	circle := NewCircle(coords2, color.RGBA{0, 255, 0, 255}, color.RGBA{0, 255, 0, 100}, 10000.0, 2.0)

	ctx.AddObject(area)
	ctx.AddObject(path)
	ctx.AddObject(marker)
	ctx.AddObject(circle)

	img, err := ctx.Render()
	if err != nil {
		t.Errorf("failed to render: %v", err)
	}

	if img.Bounds().Dx() != width || img.Bounds().Dy() != height {
		t.Errorf("unexpected image size: %d x %d; expected %d x %d", img.Bounds().Dx(), img.Bounds().Dy(), width, height)
	}
}

func TestTransformerUsesCroppedPixels(t *testing.T) {
	center := s2.LatLngFromDegrees(37.8749, -122.4194)
	for _, size := range [][2]int{{800, 600}, {801, 601}} {
		width, height := size[0], size[1]
		ctx := NewContext()
		ctx.SetSize(width, height)
		ctx.SetCenter(center)
		ctx.SetZoom(12)
		ctx.SetTileProvider(NewTileProviderNone())

		tr, err := ctx.Transformer()
		if err != nil {
			t.Fatal(err)
		}
		cx, cy := float64(width/2), float64(height/2)
		if got := tr.XYToLatLng(cx, cy); !got.ApproxEqual(center) {
			t.Errorf("size %v: center pixel maps to %v, want %v", size, got, center)
		}
		if x, y := tr.LatLngToXY(center); x != cx || y != cy {
			t.Errorf("size %v: center at (%v, %v), want (%v, %v)", size, x, y, cx, cy)
		}

		// Both sides of the cropped image must stay in the same world copy.
		for _, x := range []float64{0.5, float64(width) - 0.5} {
			got, _ := tr.LatLngToXY(tr.XYToLatLng(x, cy))
			if math.Abs(got-x) > 1e-6 {
				t.Errorf("size %v: x=%v round-tripped to %v", size, x, got)
			}
		}
	}
}
