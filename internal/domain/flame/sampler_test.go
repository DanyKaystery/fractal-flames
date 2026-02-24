package flame

import (
	"math"
	"testing"

	dcfg "hw4-fractal-flame/internal/domain/config"
)

func feq(a, b float64) bool { return math.Abs(a-b) <= 1e-12 }

func TestSamplerDeterministic(t *testing.T) {
	cat := DefaultCatalog()
	vars, err := BuildWeightedVariations([]dcfg.FunctionSpec{
		{Name: "linear", Weight: 1},
		{Name: "sinusoidal", Weight: 1},
		{Name: "spherical", Weight: 1},
		{Name: "swirl", Weight: 1},
		{Name: "horseshoe", Weight: 1},
	}, cat)
	if err != nil {
		t.Fatalf("build vars: %v", err)
	}

	mix := Mixture{Vars: vars}
	aff := []Affine{
		{A: 1, B: 0, C: 0, D: 0, E: 1, F: 0},
		{A: 0.5, B: 0, C: 0.1, D: 0, E: 0.5, F: -0.2},
	}

	s1, err := NewSampler(5, aff, mix)
	if err != nil {
		t.Fatalf("new sampler: %v", err)
	}
	s2, err := NewSampler(5, aff, mix)
	if err != nil {
		t.Fatalf("new sampler: %v", err)
	}

	a := s1.Generate(30)
	b := s2.Generate(30)

	for i := range a {
		if !feq(a[i].P.X, b[i].P.X) || !feq(a[i].P.Y, b[i].P.Y) || !feq(a[i].Color, b[i].Color) {
			t.Fatalf("diff at %d: %+v vs %+v", i, a[i], b[i])
		}
	}
}

func TestSamplerWarmupSkipsFirst20(t *testing.T) {
	cat := DefaultCatalog()
	vars, err := BuildWeightedVariations([]dcfg.FunctionSpec{
		{Name: "linear", Weight: 1},
		{Name: "sinusoidal", Weight: 1},
		{Name: "spherical", Weight: 1},
		{Name: "swirl", Weight: 1},
	}, cat)
	if err != nil {
		t.Fatalf("build vars: %v", err)
	}

	mix := Mixture{Vars: vars}
	aff := []Affine{
		{A: 1, B: 0, C: 0, D: 0, E: 1, F: 0},
		{A: 0.5, B: 0, C: 0.1, D: 0, E: 0.5, F: -0.2},
	}

	sExpected, err := NewSampler(7, aff, mix)
	if err != nil {
		t.Fatalf("new sampler: %v", err)
	}
	sGot, err := NewSampler(7, aff, mix)
	if err != nil {
		t.Fatalf("new sampler: %v", err)
	}

	for i := 0; i < WarmupIterations; i++ {
		_ = sExpected.stepOnce()
	}
	expected := sExpected.stepOnce()

	got := sGot.Next()

	if !feq(expected.P.X, got.P.X) || !feq(expected.P.Y, got.P.Y) || !feq(expected.Color, got.Color) {
		t.Fatalf("warmup mismatch: expected %+v got %+v", expected, got)
	}
}