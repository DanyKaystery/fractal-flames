package config

import (
	"fmt"

	domain "hw4-fractal-flame/internal/domain/config"
)

func Load(args []string) (domain.Config, error) {
	base := Defaults()

	cli, err := ParseCLI(args)
	if err != nil {
		return domain.Config{}, fmt.Errorf("parse cli: %w", err)
	}

	var jsonRaw RawConfig
	if cli.ConfigPath != "" {
		jsonRaw, err = LoadJSON(cli.ConfigPath)
		if err != nil {
			return domain.Config{}, fmt.Errorf("load json config: %w", err)
		}
	}

	final := Merge(base, jsonRaw, cli.Raw)
	if err := final.Validate(); err != nil {
		return domain.Config{}, fmt.Errorf("validate config: %w", err)
	}

	return final, nil
}
