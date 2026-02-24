package flame

import (
	"math"
	"testing"
)

func TestApplyRotationalSymmetry_Level1(t *testing.T) {
	p := Point{X: 1, Y: 0}
	out := ApplyRotationalSymmetry(p, 1)
	if len(out) != 1 || out[0] != p {
		t.Fatalf("unexpected: %+v", out)
	}
}

func TestApplyRotationalSymmetry_Level4(t *testing.T) {
	p := Point{X: 1, Y: 0}
	out := ApplyRotationalSymmetry(p, 4)
	if len(out) != 4 {
		t.Fatalf("expected 4 points, got %d", len(out))
	}
	q := out[1]
	if math.Abs(q.X-0) > 1e-12 || math.Abs(q.Y-1) > 1e-12 {
		t.Fatalf("expected (0,1), got %+v", q)
	}
}
