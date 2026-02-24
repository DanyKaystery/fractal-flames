package config

import (
	"fmt"
	"strconv"
	"strings"

	domain "hw4-fractal-flame/internal/domain/config"
)

func ParseFunctionsString(s string) ([]domain.FunctionSpec, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, fmt.Errorf("functions string is empty")
	}

	parts := strings.Split(s, ",")
	out := make([]domain.FunctionSpec, 0, len(parts))

	for i, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			return nil, fmt.Errorf("functions: empty item at position %d", i)
		}
		kv := strings.Split(p, ":")
		if len(kv) != 2 {
			return nil, fmt.Errorf("functions: invalid item %q", p)
		}
		name := strings.TrimSpace(kv[0])
		if name == "" {
			return nil, fmt.Errorf("functions: empty name in %q", p)
		}
		wStr := strings.TrimSpace(kv[1])
		w, err := strconv.ParseFloat(wStr, 64)
		if err != nil {
			return nil, fmt.Errorf("functions: invalid weight %q in %q: %w", wStr, p, err)
		}
		out = append(out, domain.FunctionSpec{Name: name, Weight: w})
	}

	return out, nil
}
