package config

import "hw4-fractal-flame/internal/domain/config"

func Defaults() config.Config {
	return config.Config{
		Size: config.Size{
			Width:  1920,
			Height: 1080,
		},
		IterationCount: 2500,
		OutputPath:     "result.png",
		Threads:        1,
		Seed:           5,

		Functions: []config.FunctionSpec{
			{Name: "swirl", Weight: 1.0},
			{Name: "horseshoe", Weight: 1.0},
			{Name: "spherical", Weight: 1.0},
			{Name: "sinusoidal", Weight: 1.0},
		},
		AffineParams: []config.AffineParams{
			{A: 1, B: 0, C: 0, D: 0, E: 1, F: 0},
		},

		GammaCorrection: false,
		Gamma:           2.2,
		SymmetryLevel:   1,
	}
}
