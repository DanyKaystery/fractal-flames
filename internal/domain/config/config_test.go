package config

import "testing"

func TestConfigValidate_OK(t *testing.T) {
	cfg := Config{
		Size:           Size{Width: 10, Height: 10},
		IterationCount: 1,
		OutputPath:     "x.png",
		Threads:        1,
		Seed:           1,
		Functions: []FunctionSpec{
			{Name: "swirl", Weight: 1},
			{Name: "horseshoe", Weight: 1},
			{Name: "spherical", Weight: 1},
			{Name: "sinusoidal", Weight: 1},
		},
		AffineParams:     []AffineParams{{A: 1, E: 1}},
		GammaCorrection:  false,
		Gamma:            2.2,
		SymmetryLevel:    1,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected ok, got %v", err)
	}
}

func TestConfigValidate_Errors(t *testing.T) {
	cfg := Config{
		Size:           Size{Width: 0, Height: -1},
		IterationCount: 0,
		OutputPath:     "x.jpg",
		Threads:        0,
		Seed:           1,
		Functions: []FunctionSpec{
			{Name: "", Weight: -1},
		},
		AffineParams:    nil,
		GammaCorrection: true,
		Gamma:           0,
		SymmetryLevel:   0,
	}
	if err := cfg.Validate(); err == nil {
		t.Fatalf("expected error")
	}
}
