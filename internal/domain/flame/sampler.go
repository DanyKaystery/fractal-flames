package flame

import (
	"fmt"
	"math/rand"
)

type Sampler struct {
	rng    *rand.Rand
	affine []Affine
	mix    Mixture

	p     Point
	color float64

	stepIdx int
}

func NewSampler(seed int64, affine []Affine, mix Mixture) (*Sampler, error) {
	if len(affine) == 0 {
		return nil, fmt.Errorf("affine list is empty")
	}
	if len(mix.Vars) < 4 {
		return nil, fmt.Errorf("mixture must contain at least 4 variations")
	}

	s := &Sampler{
		rng:    rand.New(rand.NewSource(seed)),
		affine: affine,
		mix:    mix,
		p:      Point{X: 0, Y: 0},
		color:  0.5,
	}
	return s, nil
}

func (s *Sampler) stepOnce() Sample {
	idx := s.rng.Intn(len(s.affine))

	ap := s.affine[idx].Apply(s.p)
	vp := s.mix.Apply(ap)

	targetColor := 0.0
	if len(s.affine) > 1 {
		targetColor = float64(idx) / float64(len(s.affine)-1)
	}
	s.color = (s.color + targetColor) * 0.5

	s.p = vp
	s.stepIdx++

	return Sample{P: s.p, Color: s.color}
}

func (s *Sampler) Next() Sample {
	for {
		sm := s.stepOnce()
		if s.stepIdx > WarmupIterations {
			return sm
		}
	}
}

func (s *Sampler) Generate(count int) []Sample {
	out := make([]Sample, 0, count)
	for i := 0; i < count; i++ {
		out = append(out, s.Next())
	}
	return out
}
