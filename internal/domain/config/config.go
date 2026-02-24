package config

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

type Size struct {
	Width  int
	Height int
}

type FunctionSpec struct {
	Name   string
	Weight float64
}

type AffineParams struct {
	A float64
	B float64
	C float64
	D float64
	E float64
	F float64
}

type Config struct {
	Size           Size
	IterationCount int
	OutputPath     string
	Threads        int
	Seed           int64

	Functions    []FunctionSpec
	AffineParams []AffineParams

	GammaCorrection bool
	Gamma           float64
	SymmetryLevel   int
}

func (c Config) Validate() error {
	var errs []error

	if c.Size.Width <= 0 {
		errs = append(errs, fmt.Errorf("width must be > 0"))
	}
	if c.Size.Height <= 0 {
		errs = append(errs, fmt.Errorf("height must be > 0"))
	}
	if c.IterationCount <= 0 {
		errs = append(errs, fmt.Errorf("iteration_count must be > 0"))
	}
	if c.Threads < 1 {
		errs = append(errs, fmt.Errorf("threads must be >= 1"))
	}
	if strings.TrimSpace(c.OutputPath) == "" {
		errs = append(errs, fmt.Errorf("output_path must not be empty"))
	} else if ext := strings.ToLower(filepath.Ext(c.OutputPath)); ext != ".png" {
		errs = append(errs, fmt.Errorf("output_path must have .png extension"))
	}

	if len(c.Functions) < 4 {
		errs = append(errs, fmt.Errorf("functions must contain at least 4 items"))
	}
	var sum float64
	for i, f := range c.Functions {
		if strings.TrimSpace(f.Name) == "" {
			errs = append(errs, fmt.Errorf("functions[%d].name must not be empty", i))
		}
		if f.Weight <= 0 {
			errs = append(errs, fmt.Errorf("functions[%d].weight must be > 0", i))
		}
		sum += f.Weight
	}
	if len(c.Functions) > 0 && sum <= 0 {
		errs = append(errs, fmt.Errorf("functions weights sum must be > 0"))
	}

	if len(c.AffineParams) < 1 {
		errs = append(errs, fmt.Errorf("affine_params must contain at least 1 transform"))
	}

	if c.SymmetryLevel < 1 {
		errs = append(errs, fmt.Errorf("symmetry_level must be >= 1"))
	}

	if c.GammaCorrection {
		if c.Gamma <= 0 {
			errs = append(errs, fmt.Errorf("gamma must be > 0 when gamma_correction enabled"))
		}
	}

	return errors.Join(errs...)
}
