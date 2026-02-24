package flame

import (
	"fmt"
	"image"
	"image/color"
	"math"
)

func RenderToRGBA(a *Accumulator, gammaCorrection bool, gamma float64) (*image.RGBA, error) {
	if a == nil {
		return nil, fmt.Errorf("accumulator is nil")
	}
	if a.W <= 0 || a.H <= 0 {
		return nil, fmt.Errorf("invalid target size")
	}
	if gammaCorrection {
		if gamma <= 0 || math.IsNaN(gamma) || math.IsInf(gamma, 0) {
			return nil, fmt.Errorf("invalid gamma")
		}
	}

	img := image.NewRGBA(image.Rect(0, 0, a.W, a.H))

	if a.MaxAlpha <= 0 {
		fillBlack(img)
		return img, nil
	}

	maxLog := math.Log(1.0 + a.MaxAlpha)

	for y := 0; y < a.H; y++ {
		for x := 0; x < a.W; x++ {
			r, g, b := downsampleAndToneMap(a, x, y, maxLog)

			if gammaCorrection {
				inv := 1.0 / gamma
				r = math.Pow(r, inv)
				g = math.Pow(g, inv)
				b = math.Pow(b, inv)
			}

			img.SetRGBA(x, y, color.RGBA{
				R: toU8(r),
				G: toU8(g),
				B: toU8(b),
				A: 255,
			})
		}
	}

	return img, nil
}

func downsampleAndToneMap(a *Accumulator, x, y int, maxLog float64) (float64, float64, float64) {
	var sumR, sumG, sumB, sumA float64

	startX := x * Supersample
	startY := y * Supersample

	for dy := 0; dy < Supersample; dy++ {
		for dx := 0; dx < Supersample; dx++ {
			bx := startX + dx
			by := startY + dy
			idx := by*a.BinsW + bx
			cell := a.Bins[idx]

			sumA += cell.Alpha
			sumR += cell.R
			sumG += cell.G
			sumB += cell.B
		}
	}

	if sumA <= 0 {
		return 0, 0, 0
	}

	avgR := sumR / sumA
	avgG := sumG / sumA
	avgB := sumB / sumA

	brightness := math.Log(1.0+sumA) / maxLog

	return clamp01(avgR * brightness), clamp01(avgG * brightness), clamp01(avgB * brightness)
}

func fillBlack(img *image.RGBA) {
	b := color.RGBA{0, 0, 0, 255}
	r := img.Bounds()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.SetRGBA(x, y, b)
		}
	}
}

func clamp01(v float64) float64 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

func toU8(v float64) uint8 {
	v = clamp01(v)
	return uint8(v*255.0 + 0.5)
}
