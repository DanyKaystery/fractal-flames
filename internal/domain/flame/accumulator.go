package flame

import "fmt"

const Supersample = 2

type PixelAccum struct {
	R     float64
	G     float64
	B     float64
	Alpha float64
}

type Accumulator struct {
	W       int
	H       int
	Vp      Viewport
	BinsW   int
	BinsH   int
	Bins    []PixelAccum
	MaxAlpha float64
}

func NewAccumulator(w, h int, vp Viewport) (*Accumulator, error) {
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("invalid size %dx%d", w, h)
	}

	bw := w * Supersample
	bh := h * Supersample

	return &Accumulator{
		W:     w,
		H:     h,
		Vp:    vp,
		BinsW: bw,
		BinsH: bh,
		Bins:  make([]PixelAccum, bw*bh),
	}, nil
}

func (a *Accumulator) indexFor(p Point) (int, bool) {
	if p.X < a.Vp.MinX || p.X >= a.Vp.MaxX || p.Y < a.Vp.MinY || p.Y >= a.Vp.MaxY {
		return 0, false
	}

	nx := (p.X - a.Vp.MinX) / (a.Vp.MaxX - a.Vp.MinX)
	ny := (p.Y - a.Vp.MinY) / (a.Vp.MaxY - a.Vp.MinY)

	x := int(nx * float64(a.BinsW))
	y := int(ny * float64(a.BinsH))

	if x < 0 || x >= a.BinsW || y < 0 || y >= a.BinsH {
		return 0, false
	}
	return y*a.BinsW + x, true
}

func (a *Accumulator) Add(s Sample) {
	idx, ok := a.indexFor(s.P)
	if !ok {
		return
	}

	c := s.Color
	if c < 0 {
		c = 0
	} else if c > 1 {
		c = 1
	}

	cell := &a.Bins[idx]
	cell.R += c
	cell.G += 0.5 * (1.0 - c)
	cell.B += 1.0 - c
	cell.Alpha += 1.0

	if cell.Alpha > a.MaxAlpha {
		a.MaxAlpha = cell.Alpha
	}
}
