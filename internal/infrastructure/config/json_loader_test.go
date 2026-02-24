package config

import (
	"os"
	"testing"
)

func TestLoadJSON_SeedMustBeInt(t *testing.T) {
	tmp := `{"size":{"width":10,"height":10},"iteration_count":1,"output_path":"a.png","threads":1,"seed":2.3,
"functions":[{"name":"swirl","weight":1},{"name":"horseshoe","weight":1},{"name":"spherical","weight":1},{"name":"sinusoidal","weight":1}],
"affine_params":[{"a":1,"b":0,"c":0,"d":0,"e":1,"f":0}]}`
	f, err := os.CreateTemp("", "cfg-*.json")
	if err != nil { t.Fatal(err) }
	defer os.Remove(f.Name())
	_, _ = f.WriteString(tmp)
	_ = f.Close()

	_, err = LoadJSON(f.Name())
	if err == nil {
		t.Fatalf("expected error for float seed")
	}
}
