package flame

type Variation interface {
	Name() string
	Apply(p Point) Point
}
