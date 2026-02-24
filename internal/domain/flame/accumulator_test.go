package flame

import "testing"

func TestAccumulatorIndexInRange(t *testing.T) {
	a, err := NewAccumulator(10, 10, DefaultViewport())
	if err != nil {
		t.Fatalf("new: %v", err)
	}

	_, ok := a.indexFor(Point{X: 0, Y: 0})
	if !ok {
		t.Fatalf("expected in range")
	}

	_, ok = a.indexFor(Point{X: 100, Y: 0})
	if ok {
		t.Fatalf("expected out of range")
	}
}

func TestAccumulatorAddIncrementsAlphaAndColor(t *testing.T) {
	a, _ := NewAccumulator(10, 10, DefaultViewport())

	s := Sample{P: Point{X: 0, Y: 0}, Color: 0.25}
	idx, ok := a.indexFor(s.P)
	if !ok {
		t.Fatalf("expected in range")
	}

	a.Add(s)
	cell := a.Bins[idx]
	if cell.Alpha != 1.0 {
		t.Fatalf("expected alpha=1 got %v", cell.Alpha)
	}
	if cell.R == 0 && cell.G == 0 && cell.B == 0 {
		t.Fatalf("expected some color accumulated")
	}

	a.Add(s)
	cell2 := a.Bins[idx]
	if cell2.Alpha != 2.0 {
		t.Fatalf("expected alpha=2 got %v", cell2.Alpha)
	}
	if a.MaxAlpha != 2.0 {
		t.Fatalf("expected MaxAlpha=2 got %v", a.MaxAlpha)
	}
}
