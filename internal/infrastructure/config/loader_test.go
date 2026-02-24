package config

import "testing"

func TestLoad_DefaultsAndCLI(t *testing.T) {
	cfg, err := Load([]string{"-w", "64", "-h", "32", "-o", "x.png"})
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Size.Width != 64 || cfg.Size.Height != 32 {
		t.Fatalf("unexpected size")
	}
	if cfg.OutputPath != "x.png" {
		t.Fatalf("unexpected output")
	}
}
