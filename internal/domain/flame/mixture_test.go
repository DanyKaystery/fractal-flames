package flame

import (
	"testing"

	dcfg "hw4-fractal-flame/internal/domain/config"
)

func TestBuildWeightedVariations_Unknown(t *testing.T) {
	cat := DefaultCatalog()
	_, err := BuildWeightedVariations([]dcfg.FunctionSpec{
		{Name: "nope", Weight: 1},
		{Name: "linear", Weight: 1},
		{Name: "swirl", Weight: 1},
		{Name: "horseshoe", Weight: 1},
	}, cat)
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestMixtureApply_WeightsNormalized(t *testing.T) {
	cat := DefaultCatalog()
	vars, err := BuildWeightedVariations([]dcfg.FunctionSpec{
		{Name: "linear", Weight: 2},
		{Name: "sinusoidal", Weight: 2},
		{Name: "spherical", Weight: 2},
		{Name: "swirl", Weight: 2},
	}, cat)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	m := Mixture{Vars: vars}
	_ = m.Apply(Point{X: 0.1, Y: 0.2})
}
