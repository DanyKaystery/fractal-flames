package png

import (
	"image"
	"os"
	"testing"
)

func TestWritePNG_OK(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))

	f, err := os.CreateTemp("", "img-*.png")
	if err != nil { t.Fatal(err) }
	path := f.Name()
	_ = f.Close()
	defer os.Remove(path)

	if err := Write(path, img); err != nil {
		t.Fatalf("write: %v", err)
	}

	st, err := os.Stat(path)
	if err != nil { t.Fatal(err) }
	if st.Size() <= 0 {
		t.Fatalf("expected non-empty file")
	}
}
