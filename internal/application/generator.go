package application

import (
	"fmt"
	"image"
	"sync"

	dcfg "hw4-fractal-flame/internal/domain/config"
	"hw4-fractal-flame/internal/domain/flame"
)

type Generator struct{}

func NewGenerator() *Generator { return &Generator{} }

func (g *Generator) Generate(cfg dcfg.Config) (image.Image, error) {
	if cfg.Threads <= 1 {
		return g.generateSingle(cfg)
	}
	return g.generateMulti(cfg)
}

func (g *Generator) generateSingle(cfg dcfg.Config) (image.Image, error) {
	plan, err := buildRenderPlan(cfg)
	if err != nil {
		return nil, err
	}

	sampler, err := flame.NewSampler(cfg.Seed, plan.affines, plan.mix)
	if err != nil {
		return nil, fmt.Errorf("new sampler: %w", err)
	}


	acc, err := flame.NewAccumulator(cfg.Size.Width, cfg.Size.Height, flame.DefaultViewport())
	if err != nil {
		return nil, fmt.Errorf("new accumulator: %w", err)
	}

	for i := 0; i < cfg.IterationCount; i++ {
		s := sampler.Next()
		points := flame.ApplyRotationalSymmetry(s.P, cfg.SymmetryLevel)
		for _, p := range points {
			acc.Add(flame.Sample{P: p, Color: s.Color})
		}
	}

	return flame.RenderToRGBA(acc, cfg.GammaCorrection, cfg.Gamma)
}

func (g *Generator) generateMulti(cfg dcfg.Config) (image.Image, error) {
	plan, err := buildRenderPlan(cfg)
	if err != nil {
		return nil, err
	}

	threads := cfg.Threads
	if threads < 2 {
		threads = 2
	}

	per := cfg.IterationCount / threads
	rem := cfg.IterationCount % threads

	accs := make([]*flame.Accumulator, threads)
	errs := make([]error, threads)

	var wg sync.WaitGroup
	wg.Add(threads)

	for i := 0; i < threads; i++ {
		i := i
		iters := per
		if i < rem {
			iters++
		}

		go func() {
			defer wg.Done()

			seed := cfg.Seed + int64(i+1)*1000003
			sampler, err := flame.NewSampler(seed, plan.affines, plan.mix)
			if err != nil {
				errs[i] = fmt.Errorf("new sampler: %w", err)
				return
			}

			acc, err := flame.NewAccumulator(cfg.Size.Width, cfg.Size.Height, flame.DefaultViewport())
			if err != nil {
				errs[i] = fmt.Errorf("new accumulator: %w", err)
				return
			}

			for k := 0; k < iters; k++ {
				s := sampler.Next()
				points := flame.ApplyRotationalSymmetry(s.P, cfg.SymmetryLevel)
				for _, p := range points {
					acc.Add(flame.Sample{P: p, Color: s.Color})
				}
			}

			accs[i] = acc
		}()
	}

	wg.Wait()

	for i := 0; i < threads; i++ {
		if errs[i] != nil {
			return nil, errs[i]
		}
		if accs[i] == nil {
			return nil, fmt.Errorf("worker %d produced nil accumulator", i)
		}
	}

	out, err := flame.NewAccumulator(cfg.Size.Width, cfg.Size.Height, flame.DefaultViewport())
	if err != nil {
		return nil, fmt.Errorf("new accumulator: %w", err)
	}
	for i := 0; i < threads; i++ {
		if err := out.MergeFrom(accs[i]); err != nil {
			return nil, fmt.Errorf("merge accumulators: %w", err)
		}
	}

	return flame.RenderToRGBA(out, cfg.GammaCorrection, cfg.Gamma)
}
