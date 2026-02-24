package flame

import "fmt"

func (a *Accumulator) MergeFrom(b *Accumulator) error {
	if a == nil || b == nil {
		return fmt.Errorf("nil accumulator")
	}
	if a.BinsW != b.BinsW || a.BinsH != b.BinsH {
		return fmt.Errorf("bins size mismatch")
	}
	if len(a.Bins) != len(b.Bins) {
		return fmt.Errorf("bins length mismatch")
	}

	for i := range a.Bins {
		a.Bins[i].R += b.Bins[i].R
		a.Bins[i].G += b.Bins[i].G
		a.Bins[i].B += b.Bins[i].B
		a.Bins[i].Alpha += b.Bins[i].Alpha
	}

	if b.MaxAlpha > a.MaxAlpha {
		a.MaxAlpha = b.MaxAlpha
	}

	a.MaxAlpha = 0
	for i := range a.Bins {
		if a.Bins[i].Alpha > a.MaxAlpha {
			a.MaxAlpha = a.Bins[i].Alpha
		}
	}

	return nil
}
