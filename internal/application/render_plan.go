package application

import (
	"fmt"

	dcfg "hw4-fractal-flame/internal/domain/config"
	"hw4-fractal-flame/internal/domain/flame"
)

type renderPlan struct {
	mix     flame.Mixture
	affines []flame.Affine
}

func buildRenderPlan(cfg dcfg.Config) (renderPlan, error) {
	cat := flame.DefaultCatalog()

	wvars, err := flame.BuildWeightedVariations(cfg.Functions, cat)
	if err != nil {
		return renderPlan{}, fmt.Errorf("build weighted variations: %w", err)
	}

	return renderPlan{
		mix:     flame.Mixture{Vars: wvars},
		affines: flame.AffinesFromConfig(cfg.AffineParams),
	}, nil
}
