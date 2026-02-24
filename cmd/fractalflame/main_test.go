package main

import (
	"os"
	"testing"
)

func TestRunCreatesPNG(t *testing.T) {
	tmp, err := os.CreateTemp("", "flame-*.png")
	if err != nil {
		t.Fatal(err)
	}
	path := tmp.Name()
	_ = tmp.Close()
	_ = os.Remove(path)
	defer os.Remove(path)

	args := []string{
		"-w", "64",
		"-h", "64",
		"-i", "200",
		"-t", "1",
		"--seed", "5",
		"-o", path,
		"-f", "swirl:1.0,horseshoe:1.0,spherical:1.0,sinusoidal:1.0",
		"-ap", "1,0,0,0,1,0/0.3,1,-0.2,0.4,1,1",
		"-s", "1",
	}

	if err := run(args); err != nil {
		t.Fatalf("run failed: %v", err)
	}

	st, err := os.Stat(path)
	if err != nil {
		t.Fatalf("expected output file: %v", err)
	}
	if st.Size() <= 0 {
		t.Fatalf("expected non-empty output")
	}
}
