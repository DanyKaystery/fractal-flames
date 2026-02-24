package flame

import (
	"fmt"
)

type Catalog struct {
	m map[string]Variation
}

func DefaultCatalog() Catalog {
	c := Catalog{m: map[string]Variation{}}
	c.Register(Linear{})
	c.Register(Sinusoidal{})
	c.Register(Spherical{})
	c.Register(Swirl{})
	c.Register(Horseshoe{})
	return c
}

func (c *Catalog) Register(v Variation) {
	c.m[v.Name()] = v
}

func (c Catalog) Get(name string) (Variation, bool) {
	v, ok := c.m[name]
	return v, ok
}

func (c Catalog) MustGet(name string) Variation {
	v, ok := c.Get(name)
	if !ok {
		panic(fmt.Sprintf("unknown variation: %s", name))
	}
	return v
}
