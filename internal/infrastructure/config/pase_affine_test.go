package config

import "testing"

func TestParseAffineParamsString_OK(t *testing.T) {
	ap, err := ParseAffineParamsString("1,0,0,0,1,0/0.3,1,-0.2,0.4,1,1")
	if err != nil {
		t.Fatalf("expected ok, got %v", err)
	}
	if len(ap) != 2 {
		t.Fatalf("expected 2, got %d", len(ap))
	}
}

func TestParseAffineParamsString_Bad(t *testing.T) {
	_, err := ParseAffineParamsString("1,2,3")
	if err == nil {
		t.Fatalf("expected error")
	}
}
