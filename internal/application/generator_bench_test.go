package application

import (
	"fmt"
	"testing"

	dcfg "hw4-fractal-flame/internal/domain/config"
)

func benchmarkConfig(threads int) dcfg.Config {
	return dcfg.Config{
		Size:           dcfg.Size{Width: 320, Height: 180},
		IterationCount: 200000,
		OutputPath:     "x.png",
		Threads:        threads,
		Seed:           32,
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
}

func BenchmarkGenerate(b *testing.B) {
	gen := NewGenerator()
	threads := []int{1, 2, 4, 8}

	for _, th := range threads {
		cfg := benchmarkConfig(th)

		b.Run(fmt.Sprintf("threads_%d", th), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_, err := gen.Generate(cfg)
				if err != nil {
					b.Fatalf("generate: %v", err)
				}
			}
		})
	}
}
