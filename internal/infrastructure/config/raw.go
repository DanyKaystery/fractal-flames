package config

import "hw4-fractal-flame/internal/domain/config"

type RawConfig struct {
	Width          *int
	Height         *int
	IterationCount *int
	OutputPath     *string
	Threads        *int
	Seed           *int64

	Functions    *[]config.FunctionSpec
	AffineParams *[]config.AffineParams

	GammaCorrection *bool
	Gamma           *float64
	SymmetryLevel   *int
}

func Merge(base config.Config, jsonRaw, cliRaw RawConfig) config.Config {
	cfg := base
	apply := func(r RawConfig) {
		if r.Width != nil {
			cfg.Size.Width = *r.Width
		}
		if r.Height != nil {
			cfg.Size.Height = *r.Height
		}
		if r.IterationCount != nil {
			cfg.IterationCount = *r.IterationCount
		}
		if r.OutputPath != nil {
			cfg.OutputPath = *r.OutputPath
		}
		if r.Threads != nil {
			cfg.Threads = *r.Threads
		}
		if r.Seed != nil {
			cfg.Seed = *r.Seed
		}
		if r.Functions != nil {
			cfg.Functions = *r.Functions
		}
		if r.AffineParams != nil {
			cfg.AffineParams = *r.AffineParams
		}
		if r.GammaCorrection != nil {
			cfg.GammaCorrection = *r.GammaCorrection
		}
		if r.Gamma != nil {
			cfg.Gamma = *r.Gamma
		}
		if r.SymmetryLevel != nil {
			cfg.SymmetryLevel = *r.SymmetryLevel
		}
	}

	apply(jsonRaw)
	apply(cliRaw)
	return cfg
}
