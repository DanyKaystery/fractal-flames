package config

import (
	"fmt"
	"strconv"
	"strings"

	domain "hw4-fractal-flame/internal/domain/config"
)

func ParseAffineParamsString(s string) ([]domain.AffineParams, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, fmt.Errorf("affine_params string is empty")
	}

	items := strings.Split(s, "/")
	out := make([]domain.AffineParams, 0, len(items))

	for i, it := range items {
		it = strings.TrimSpace(it)
		if it == "" {
			return nil, fmt.Errorf("affine_params: empty transform at position %d", i)
		}
		nums := strings.Split(it, ",")
		if len(nums) != 6 {
			return nil, fmt.Errorf("affine_params: transform %d must have 6 numbers, got %d", i, len(nums))
		}
		vals := make([]float64, 6)
		for j := 0; j < 6; j++ {
			vStr := strings.TrimSpace(nums[j])
			v, err := strconv.ParseFloat(vStr, 64)
			if err != nil {
				return nil, fmt.Errorf("affine_params: invalid float %q at transform %d index %d: %w", vStr, i, j, err)
			}
			vals[j] = v
		}
		out = append(out, domain.AffineParams{
			A: vals[0], B: vals[1], C: vals[2],
			D: vals[3], E: vals[4], F: vals[5],
		})
	}

	return out, nil
}
