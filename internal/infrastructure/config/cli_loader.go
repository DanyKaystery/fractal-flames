package config

import (
	"flag"
	"fmt"

	domain "hw4-fractal-flame/internal/domain/config"
)

type CLIResult struct {
	ConfigPath string
	Raw        RawConfig
}

func ParseCLI(args []string) (CLIResult, error) {
	fs := flag.NewFlagSet("fractalflame", flag.ContinueOnError)

	var (
		width  int
		height int

		seed int64

		iters   int
		out     string
		threads int

		affineStr string
		funcStr   string

		cfgPath string

		gammaCorrection bool
		gamma           float64
		symmetry        int
	)

	fs.IntVar(&width, "w", 0, "image width")
	fs.IntVar(&width, "width", 0, "image width")
	fs.IntVar(&height, "h", 0, "image height")
	fs.IntVar(&height, "height", 0, "image height")

	fs.Int64Var(&seed, "seed", 0, "rng seed (int64)")

	fs.IntVar(&iters, "i", 0, "iteration count")
	fs.IntVar(&iters, "iteration-count", 0, "iteration count")
	fs.StringVar(&out, "o", "", "output path (.png)")
	fs.StringVar(&out, "output-path", "", "output path (.png)")
	fs.IntVar(&threads, "t", 0, "threads")
	fs.IntVar(&threads, "threads", 0, "threads")

	fs.StringVar(&affineStr, "ap", "", "affine params string")
	fs.StringVar(&affineStr, "affine-params", "", "affine params string")
	fs.StringVar(&funcStr, "f", "", "functions string")
	fs.StringVar(&funcStr, "functions", "", "functions string")

	fs.StringVar(&cfgPath, "config", "", "path to json config")

	fs.BoolVar(&gammaCorrection, "g", false, "enable gamma correction")
	fs.BoolVar(&gammaCorrection, "gamma-correction", false, "enable gamma correction")
	fs.Float64Var(&gamma, "gamma", 0, "gamma value")
	fs.IntVar(&symmetry, "s", 0, "symmetry level")
	fs.IntVar(&symmetry, "symmetry-level", 0, "symmetry level")

	if err := fs.Parse(args); err != nil {
		return CLIResult{}, err
	}

	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })

	var raw RawConfig
	if set["w"] || set["width"] {
		raw.Width = &width
	}
	if set["h"] || set["height"] {
		raw.Height = &height
	}
	if set["seed"] {
		raw.Seed = &seed
	}
	if set["i"] || set["iteration-count"] {
		raw.IterationCount = &iters
	}
	if set["o"] || set["output-path"] {
		raw.OutputPath = &out
	}
	if set["t"] || set["threads"] {
		raw.Threads = &threads
	}
	if set["ap"] || set["affine-params"] {
		ap, err := ParseAffineParamsString(affineStr)
		if err != nil {
			return CLIResult{}, fmt.Errorf("parse affine-params: %w", err)
		}
		raw.AffineParams = &ap
	}
	if set["f"] || set["functions"] {
		fn, err := ParseFunctionsString(funcStr)
		if err != nil {
			return CLIResult{}, fmt.Errorf("parse functions: %w", err)
		}
		raw.Functions = &fn
	}

	if set["g"] || set["gamma-correction"] {
		raw.GammaCorrection = &gammaCorrection
	}
	if set["gamma"] {
		raw.Gamma = &gamma
	}
	if set["s"] || set["symmetry-level"] {
		raw.SymmetryLevel = &symmetry
	}

	_ = domain.Config{}

	return CLIResult{ConfigPath: cfgPath, Raw: raw}, nil
}
