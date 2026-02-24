package application

import (
	"testing"

	dcfg "hw4-fractal-flame/internal/domain/config"
)

func TestGeneratorMultiSmoke(t *testing.T) {
	cfg := dcfg.Config{
		Size:           dcfg.Size{Width: 64, Height: 64},
		IterationCount: 2000,
		OutputPath:     "x.png",
		Threads:        2,
		Seed:           5,
		Functions: []dcfg.FunctionSpec{
			{Name: "swirl", Weight: 1},
			{Name: "horseshoe", Weight: 1},
			{Name: "spherical", Weight: 1},
			{Name: "sinusoidal", Weight: 1},
		},
		AffineParams: []dcfg.AffineParams{
			{A: 1, B: 0, C: 0, D: 0, E: 1, F: 0},
			{A: 0.3, B: 1.0, C: -0.2, D: 0.4, E: 1.0, F: 1.0},
		},
		GammaCorrection: false,
		Gamma:           2.2,
		SymmetryLevel:   1,
	}

	gen := NewGenerator()
	img, err := gen.Generate(cfg)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if img.Bounds().Dx() != 64 || img.Bounds().Dy() != 64 {
		t.Fatalf("unexpected bounds: %v", img.Bounds())
	}
}
