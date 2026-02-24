package flame

type Viewport struct {
	MinX float64
	MaxX float64
	MinY float64
	MaxY float64
}

func DefaultViewport() Viewport {
	return Viewport{
		MinX: -1.5,
		MaxX: 1.5,
		MinY: -1.5,
		MaxY: 1.5,
	}
}
