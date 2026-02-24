package config

import "testing"

func TestParseFunctionsString_OK(t *testing.T) {
	_, err := ParseFunctionsString("swirl:1.0,horseshoe:0.8,spherical:1,sinusoidal:2")
	if err != nil {
		t.Fatalf("expected ok, got %v", err)
	}
}

func TestParseFunctionsString_Bad(t *testing.T) {
	_, err := ParseFunctionsString("swirl:abc")
	if err == nil {
		t.Fatalf("expected error")
	}
}
