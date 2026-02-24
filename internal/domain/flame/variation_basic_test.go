package flame

import (
	"math"
	"testing"
)

func almostEqual(a, b, eps float64) bool { return math.Abs(a-b) <= eps }

func TestLinear(t *testing.T) {
	v := Linear{}
	p := Point{X: 0.25, Y: -0.5}
	q := v.Apply(p)
	if q != p {
		t.Fatalf("expected %v got %v", p, q)
	}
}

func TestSinusoidal(t *testing.T) {
	v := Sinusoidal{}
	p := Point{X: 1.0, Y: -2.0}
	q := v.Apply(p)
	if !almostEqual(q.X, math.Sin(1.0), 1e-12) || !almostEqual(q.Y, math.Sin(-2.0), 1e-12) {
		t.Fatalf("unexpected result: %+v", q)
	}
}

func TestSpherical(t *testing.T) {
	v := Spherical{}
	p := Point{X: 2.0, Y: 1.0}
	q := v.Apply(p)
	if !almostEqual(q.X, 2.0/5.0, 1e-12) || !almostEqual(q.Y, 1.0/5.0, 1e-12) {
		t.Fatalf("unexpected result: %+v", q)
	}
}

func TestSwirl(t *testing.T) {
	v := Swirl{}
	p := Point{X: 1.0, Y: 2.0}
	r2 := 5.0
	expX := 1.0*math.Sin(r2) - 2.0*math.Cos(r2)
	expY := 1.0*math.Cos(r2) + 2.0*math.Sin(r2)
	q := v.Apply(p)
	if !almostEqual(q.X, expX, 1e-12) || !almostEqual(q.Y, expY, 1e-12) {
		t.Fatalf("unexpected result: %+v", q)
	}
}

func TestHorseshoe(t *testing.T) {
	v := Horseshoe{}
	p := Point{X: 1.0, Y: 2.0}
	r := math.Sqrt(5.0)
	expX := (1.0 / r) * ((1.0 - 2.0) * (1.0 + 2.0))
	expY := (1.0 / r) * (2.0 * 1.0 * 2.0)
	q := v.Apply(p)
	if !almostEqual(q.X, expX, 1e-12) || !almostEqual(q.Y, expY, 1e-12) {
		t.Fatalf("unexpected result: %+v", q)
	}
}
