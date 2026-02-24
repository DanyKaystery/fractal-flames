package flame

import "math"

func ApplyRotationalSymmetry(p Point, level int) []Point {
	if level <= 1 {
		return []Point{p}
	}

	out := make([]Point, 0, level)
	step := 2.0 * math.Pi / float64(level)

	for i := 0; i < level; i++ {
		angle := step * float64(i)
		s, c := math.Sincos(angle)
		out = append(out, Point{
			X: p.X*c - p.Y*s,
			Y: p.X*s + p.Y*c,
		})
	}

	return out
}
