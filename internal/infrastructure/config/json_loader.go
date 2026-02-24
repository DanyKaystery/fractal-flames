package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	domain "hw4-fractal-flame/internal/domain/config"
)

type jsonSize struct {
	Width  *int `json:"width"`
	Height *int `json:"height"`
}

type jsonFunction struct {
	Name   string  `json:"name"`
	Weight float64 `json:"weight"`
}

type jsonAffine struct {
	A float64 `json:"a"`
	B float64 `json:"b"`
	C float64 `json:"c"`
	D float64 `json:"d"`
	E float64 `json:"e"`
	F float64 `json:"f"`
}

type jsonConfig struct {
	Size           *jsonSize       `json:"size"`
	IterationCount *int            `json:"iteration_count"`
	OutputPath     *string         `json:"output_path"`
	Threads        *int            `json:"threads"`
	Seed           *json.Number    `json:"seed"`
	Functions      []jsonFunction  `json:"functions"`
	AffineParams   []jsonAffine    `json:"affine_params"`
	GammaCorrection *bool          `json:"gamma_correction"`
	Gamma          *float64        `json:"gamma"`
	SymmetryLevel  *int            `json:"symmetry_level"`
}

func LoadJSON(path string) (RawConfig, error) {
	f, err := os.Open(path)
	if err != nil {
		return RawConfig{}, fmt.Errorf("open config file: %w", err)
	}
	defer f.Close()

	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	dec.UseNumber()

	var jc jsonConfig
	if err := dec.Decode(&jc); err != nil {
		return RawConfig{}, fmt.Errorf("decode json: %w", err)
	}

	var raw RawConfig
	if jc.Size != nil {
		raw.Width = jc.Size.Width
		raw.Height = jc.Size.Height
	}
	raw.IterationCount = jc.IterationCount
	raw.OutputPath = jc.OutputPath
	raw.Threads = jc.Threads
	raw.GammaCorrection = jc.GammaCorrection
	raw.Gamma = jc.Gamma
	raw.SymmetryLevel = jc.SymmetryLevel

	if jc.Seed != nil {
		s := jc.Seed.String()
		if strings.ContainsAny(s, ".eE") {
			return RawConfig{}, fmt.Errorf("seed must be int64, got %q", s)
		}
		v, err := jc.Seed.Int64()
		if err != nil {
			return RawConfig{}, fmt.Errorf("seed must be int64, got %q: %w", s, err)
		}
		raw.Seed = &v
	}

	if len(jc.Functions) > 0 {
		fs := make([]domain.FunctionSpec, 0, len(jc.Functions))
		for _, f := range jc.Functions {
			fs = append(fs, domain.FunctionSpec{Name: f.Name, Weight: f.Weight})
		}
		raw.Functions = &fs
	}

	if len(jc.AffineParams) > 0 {
		ap := make([]domain.AffineParams, 0, len(jc.AffineParams))
		for _, a := range jc.AffineParams {
			ap = append(ap, domain.AffineParams{A: a.A, B: a.B, C: a.C, D: a.D, E: a.E, F: a.F})
		}
		raw.AffineParams = &ap
	}

	return raw, nil
}
