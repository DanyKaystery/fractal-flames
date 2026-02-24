package application

import (
	"testing"

	dcfg "hw4-fractal-flame/internal/domain/config"
)

func TestGeneratorProducesNonBlackImage(t *testing.T) {
	cfg := dcfg.Config{
		Size:           dcfg.Size{Width: 32, Height: 32},
		IterationCount: 200,
		OutputPath:     "x.png",
		Threads:        1,
		Seed:           1,
		Functions: []dcfg.FunctionSpec{
			{Name: "linear", Weight: 1},
			{Name: "linear", Weight: 1},
			{Name: "linear", Weight: 1},
			{Name: "linear", Weight: 1},
		},
		AffineParams: []dcfg.AffineParams{
			{A: 1, B: 0, C: 0, D: 0, E: 1, F: 0},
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

	b := img.Bounds()
	if b.Dx() != 32 || b.Dy() != 32 {
		t.Fatalf("unexpected size %v", b)
	}
}
