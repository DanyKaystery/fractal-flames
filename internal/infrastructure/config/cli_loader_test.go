package config

import "testing"

func TestParseCLI_SetsOnlyProvidedFlags(t *testing.T) {
	res, err := ParseCLI([]string{"-w", "123", "-o", "a.png"})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	if res.Raw.Width == nil || *res.Raw.Width != 123 {
		t.Fatalf("width not set")
	}
	if res.Raw.OutputPath == nil || *res.Raw.OutputPath != "a.png" {
		t.Fatalf("output not set")
	}
	if res.Raw.Height != nil {
		t.Fatalf("height should not be set")
	}
}
