package flame

import (
	"testing"
)

func TestRenderEmptyAccumulatorBlack(t *testing.T) {
	a, err := NewAccumulator(4, 3, DefaultViewport())
	if err != nil {
		t.Fatalf("new: %v", err)
	}

	img, err := RenderToRGBA(a, false, 2.2)
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			c := img.RGBAAt(x, y)
			if c.R != 0 || c.G != 0 || c.B != 0 || c.A != 255 {
				t.Fatalf("expected black at %d,%d got %+v", x, y, c)
			}
		}
	}
}

func TestRenderGammaChangesBrightness(t *testing.T) {
	a, _ := NewAccumulator(2, 2, DefaultViewport())

	s := Sample{P: Point{X: 0, Y: 0}, Color: 0.2}
	for i := 0; i < 100; i++ {
		a.Add(s)
	}

	imgNo, err := RenderToRGBA(a, false, 2.2)
	if err != nil {
		t.Fatalf("render no gamma: %v", err)
	}
	imgYes, err := RenderToRGBA(a, true, 2.2)
	if err != nil {
		t.Fatalf("render gamma: %v", err)
	}

	c1 := imgNo.RGBAAt(1, 1)
	c2 := imgYes.RGBAAt(1, 1)

	if c1 == c2 {
		t.Fatalf("expected gamma to change pixel")
	}
}
