package config

import (
	dcfg "hw4-fractal-flame/internal/domain/config"
	"testing"
)

func TestMergePriority(t *testing.T) {
	base := dcfg.Config{
		Size: dcfg.Size{Width: 10, Height: 10},
		OutputPath: "a.png",
		IterationCount: 1,
		Threads: 1,
		Seed: 1,
		Functions: []dcfg.FunctionSpec{
			{Name: "swirl", Weight: 1},
			{Name: "horseshoe", Weight: 1},
			{Name: "spherical", Weight: 1},
			{Name: "sinusoidal", Weight: 1},
		},
		AffineParams: []dcfg.AffineParams{{A: 1, E: 1}},
		SymmetryLevel: 1,
		Gamma: 2.2,
	}

	jw := 20
	cw := 30

	jsonRaw := RawConfig{Width: &jw}
	cliRaw := RawConfig{Width: &cw}

	out := Merge(base, jsonRaw, cliRaw)
	if out.Size.Width != 30 {
		t.Fatalf("expected cli override, got %d", out.Size.Width)
	}
}
