//go:build llgo.interp

package spx

func (*Game) MouseX() float64         { return MouseX() }
func (*Game) MouseY() float64         { return MouseY() }
func (*Game) MousePressed() bool      { return MousePressed() }
func (*Game) KeyPressed(key Key) bool { return KeyPressed(key) }
func (*Game) Timer() Seconds          { return Timer() }
func (*Game) ResetTimer()             { ResetTimer() }
func (*Game) EraseAll()               { EraseAll() }

type Color struct {
	X_0, X_1, X_2, X_3 float64
}

func NewColor(value any) Color {
	// Packed RGB is common inside pen loops. Decode it locally instead of
	// making a host call for every pixel. Other formats use SPX's parser.
	switch v := value.(type) {
	case int:
		return packedColor(v)
	case float64:
		return packedColor(int(v))
	}
	r, g, b, a := ColorComponents(value)
	return Color{r, g, b, a}
}

func packedColor(rgb int) Color {
	alpha := uint8(rgb >> 24)
	if alpha == 0 {
		alpha = 255
	}
	return Color{float64(uint8(rgb>>16)) / 255, float64(uint8(rgb>>8)) / 255, float64(uint8(rgb)) / 255, float64(alpha) / 255}
}

func HSB(hue, saturation, brightness float64) Color {
	return HSBA(hue, saturation, brightness, 100)
}

func HSBA(hue, saturation, brightness, alpha float64) Color {
	r, g, b, a := HSBAComponents(hue, saturation, brightness, alpha)
	return Color{r, g, b, a}
}

func (s *SpriteImpl) SetPenColor__0(c Color) {
	s.Actor.SetPenRGBA(c.X_0, c.X_1, c.X_2, c.X_3)
}

func (s *SpriteImpl) spriteActor() *Actor { return s.Actor }

func (s *SpriteImpl) Touching__0(other interface{ spriteActor() *Actor }) bool {
	return other != nil && s.Actor.TouchingActor(other.spriteActor())
}

func (s *SpriteImpl) TouchingColor__0(c Color) bool {
	return s.Actor.TouchingRGBA(c.X_0, c.X_1, c.X_2, c.X_3)
}

func (s *SpriteImpl) TouchingColor__1(c, target Color) bool {
	return s.Actor.TouchingRGBAPair(c.X_0, c.X_1, c.X_2, c.X_3, target.X_0, target.X_1, target.X_2, target.X_3)
}
