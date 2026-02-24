package flame

import "testing"

func TestAccumulatorMergeFrom(t *testing.T) {
	a, _ := NewAccumulator(2, 2, DefaultViewport())
	b, _ := NewAccumulator(2, 2, DefaultViewport())

	s1 := Sample{P: Point{X: 0, Y: 0}, Color: 0.2}
	s2 := Sample{P: Point{X: 0, Y: 0}, Color: 0.7}

	a.Add(s1)
	b.Add(s2)
	b.Add(s2)

	if err := a.MergeFrom(b); err != nil {
		t.Fatalf("merge: %v", err)
	}

	idx, ok := a.indexFor(Point{X: 0, Y: 0})
	if !ok {
		t.Fatalf("index")
	}

	cell := a.Bins[idx]
	if cell.Alpha != 3 {
		t.Fatalf("expected alpha=3 got %v", cell.Alpha)
	}
	if a.MaxAlpha != 3 {
		t.Fatalf("expected MaxAlpha=3 got %v", a.MaxAlpha)
	}
}
