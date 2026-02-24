package flame

import dcfg "hw4-fractal-flame/internal/domain/config"

func AffinesFromConfig(params []dcfg.AffineParams) []Affine {
	out := make([]Affine, 0, len(params))
	for _, p := range params {
		out = append(out, Affine{
			A: p.A, B: p.B, C: p.C,
			D: p.D, E: p.E, F: p.F,
		})
	}
	return out
}
