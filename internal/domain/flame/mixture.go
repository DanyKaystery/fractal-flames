package flame

import (
	"fmt"
	"math"
	"sort"

	dcfg "hw4-fractal-flame/internal/domain/config"
)

type WeightedVariation struct {
	Name   string
	Weight float64
	Var    Variation
}

func BuildWeightedVariations(specs []dcfg.FunctionSpec, cat Catalog) ([]WeightedVariation, error) {
	if len(specs) == 0 {
		return nil, fmt.Errorf("functions list is empty")
	}

	sum := 0.0
	out := make([]WeightedVariation, 0, len(specs))

	for i, s := range specs {
		if s.Weight <= 0 {
			return nil, fmt.Errorf("functions[%d]: weight must be > 0", i)
		}
		v, ok := cat.Get(s.Name)
		if !ok {
			return nil, fmt.Errorf("functions[%d]: unknown variation %q", i, s.Name)
		}
		sum += s.Weight
		out = append(out, WeightedVariation{Name: s.Name, Weight: s.Weight, Var: v})
	}

	if sum <= 0 || math.IsNaN(sum) || math.IsInf(sum, 0) {
		return nil, fmt.Errorf("functions weights sum invalid")
	}

	for i := range out {
		out[i].Weight = out[i].Weight / sum
	}

	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

type Mixture struct {
	Vars []WeightedVariation
}

func (m Mixture) Apply(p Point) Point {
	var x, y float64
	for _, wv := range m.Vars {
		q := wv.Var.Apply(p)
		x += wv.Weight * q.X
		y += wv.Weight * q.Y
	}
	return Point{X: x, Y: y}
}
