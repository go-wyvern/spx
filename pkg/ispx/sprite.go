package ispx

import "github.com/goplus/spx/v4"

// The guest owns its color tuples. Cross the object boundary by value.
func (*scriptGame) ColorComponents(v any) (float64, float64, float64, float64) {
	c := spx.NewColor(v)
	return c.X_0, c.X_1, c.X_2, c.X_3
}

func (*scriptGame) HSBAComponents(h, s, b, a float64) (float64, float64, float64, float64) {
	c := spx.HSBA(h, s, b, a)
	return c.X_0, c.X_1, c.X_2, c.X_3
}

func (s *scriptSprite) TouchingActor(other *scriptSprite) bool {
	return other != nil && s.Touching__0(other)
}

func (s *scriptSprite) TouchingRGBA(r, g, b, a float64) bool {
	return s.TouchingColor__0(spx.Color{X_0: r, X_1: g, X_2: b, X_3: a})
}

func (s *scriptSprite) TouchingRGBAPair(r1, g1, b1, a1, r2, g2, b2, a2 float64) bool {
	return s.TouchingColor__1(spx.Color{X_0: r1, X_1: g1, X_2: b1, X_3: a1}, spx.Color{X_0: r2, X_1: g2, X_2: b2, X_3: a2})
}

func (s *scriptSprite) SetPenRGBA(r, g, b, a float64) {
	s.SetPenColor__0(spx.Color{X_0: r, X_1: g, X_2: b, X_3: a})
}
