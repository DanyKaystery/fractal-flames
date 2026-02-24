package flame

import "math"

const eps = 1e-12

type Linear struct{}
func (Linear) Name() string { return "linear" }
func (Linear) Apply(p Point) Point { return p }

type Sinusoidal struct{}
func (Sinusoidal) Name() string { return "sinusoidal" }
func (Sinusoidal) Apply(p Point) Point {
	return Point{X: math.Sin(p.X), Y: math.Sin(p.Y)}
}

type Spherical struct{}
func (Spherical) Name() string { return "spherical" }
func (Spherical) Apply(p Point) Point {
	r2 := p.X*p.X + p.Y*p.Y
	if r2 < eps {
		return Point{}
	}
	inv := 1.0 / r2
	return Point{X: p.X * inv, Y: p.Y * inv}
}

type Swirl struct{}
func (Swirl) Name() string { return "swirl" }
func (Swirl) Apply(p Point) Point {
	r2 := p.X*p.X + p.Y*p.Y
	s := math.Sin(r2)
	c := math.Cos(r2)
	return Point{
		X: p.X*s - p.Y*c,
		Y: p.X*c + p.Y*s,
	}
}

type Horseshoe struct{}
func (Horseshoe) Name() string { return "horseshoe" }
func (Horseshoe) Apply(p Point) Point {
	r2 := p.X*p.X + p.Y*p.Y
	r := math.Sqrt(r2)
	if r < eps {
		return Point{}
	}
	inv := 1.0 / r
	return Point{
		X: inv * ((p.X - p.Y) * (p.X + p.Y)),
		Y: inv * (2.0 * p.X * p.Y),
	}
}
