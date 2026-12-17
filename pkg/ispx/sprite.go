package ispx

import (
	"reflect"

	"github.com/goplus/spx/v4"
	"github.com/xgo-dev/llgo/interp"
)

func (g *scriptGame) bindSprites(pkg *interp.HostPackage) {
	pkg.Types["EffectKind"] = reflect.TypeFor[spx.EffectKind]()
	pkg.Types["SwitchAction"] = reflect.TypeOf(spx.Next)
	pkg.Types["SpecialObject"] = reflect.TypeOf(spx.Mouse)
	pkg.Types["PenColorParam"] = reflect.TypeFor[spx.PenColorParam]()
	pkg.Funcs["MouseX"] = g.MouseX
	pkg.Funcs["MouseY"] = g.MouseY
	pkg.Funcs["MousePressed"] = g.MousePressed
	pkg.Funcs["KeyPressed"] = g.KeyPressed
	pkg.Funcs["Timer"] = g.Timer
	pkg.Funcs["ResetTimer"] = g.ResetTimer
	pkg.Funcs["EraseAll"] = g.EraseAll
	// LLGo passes scalar values across the bridge. Keep the tuple in the
	// guest and reconstruct colors by value, without allocating host handles.
	pkg.Funcs["ColorComponents"] = func(v any) (float64, float64, float64, float64) {
		c := spx.NewColor(v)
		return c.X_0, c.X_1, c.X_2, c.X_3
	}
	pkg.Funcs["HSBAComponents"] = func(h, s, b, a float64) (float64, float64, float64, float64) {
		c := spx.HSBA(h, s, b, a)
		return c.X_0, c.X_1, c.X_2, c.X_3
	}

	methods := pkg.Objects["Actor"].Methods
	methods["Name"] = (*spx.SpriteImpl).Name
	methods["IsCloned"] = (*spx.SpriteImpl).IsCloned
	methods["Show"] = (*spx.SpriteImpl).Show
	methods["Hide"] = (*spx.SpriteImpl).Hide
	methods["Visible"] = (*spx.SpriteImpl).Visible
	methods["CostumeName"] = (*spx.SpriteImpl).CostumeName
	methods["CostumeIndex"] = (*spx.SpriteImpl).CostumeIndex
	methods["SetCostume__0"] = (*spx.SpriteImpl).SetCostume__0
	methods["SetCostume__1"] = (*spx.SpriteImpl).SetCostume__1
	methods["SetCostume__2"] = (*spx.SpriteImpl).SetCostume__2
	methods["SetCostume__3"] = (*spx.SpriteImpl).SetCostume__3
	methods["SetGraphicEffect"] = (*spx.SpriteImpl).SetGraphicEffect
	methods["ChangeGraphicEffect"] = (*spx.SpriteImpl).ChangeGraphicEffect
	methods["ClearGraphicEffects"] = (*spx.SpriteImpl).ClearGraphicEffects

	methods["Move__0"] = (*spx.SpriteImpl).Move__0
	methods["Move__1"] = (*spx.SpriteImpl).Move__1
	methods["ChangeXYpos"] = (*spx.SpriteImpl).ChangeXYpos
	methods["Heading"] = (*spx.SpriteImpl).Heading
	methods["SetHeading"] = (*spx.SpriteImpl).SetHeading
	methods["ChangeHeading"] = (*spx.SpriteImpl).ChangeHeading
	methods["Size"] = (*spx.SpriteImpl).Size
	methods["SetSize"] = (*spx.SpriteImpl).SetSize
	methods["ChangeSize"] = (*spx.SpriteImpl).ChangeSize
	methods["BounceOffEdge"] = (*spx.SpriteImpl).BounceOffEdge

	// Object targets preserve the specific instance, including clones.
	// Name targets use the engine's own class-wide lookup.
	methods["TouchingActor"] = func(s, other *spx.SpriteImpl) bool {
		target := g.actorSprite(other)
		return target != nil && s.Touching__0(target)
	}
	methods["Touching__1"] = (*spx.SpriteImpl).Touching__1
	methods["Touching__2"] = (*spx.SpriteImpl).Touching__2
	methods["TouchingRGBA"] = func(s *spx.SpriteImpl, r, g, b, a float64) bool {
		return s.TouchingColor__0(spx.Color{X_0: r, X_1: g, X_2: b, X_3: a})
	}
	methods["TouchingRGBAPair"] = func(s *spx.SpriteImpl, r1, g1, b1, a1, r2, g2, b2, a2 float64) bool {
		return s.TouchingColor__1(spx.Color{X_0: r1, X_1: g1, X_2: b1, X_3: a1}, spx.Color{X_0: r2, X_1: g2, X_2: b2, X_3: a2})
	}

	methods["PenUp"] = (*spx.SpriteImpl).PenUp
	methods["PenDown"] = (*spx.SpriteImpl).PenDown
	methods["SetPenSize"] = (*spx.SpriteImpl).SetPenSize
	methods["ChangePenSize"] = (*spx.SpriteImpl).ChangePenSize
	methods["SetPenRGBA"] = func(s *spx.SpriteImpl, r, g, b, a float64) {
		s.SetPenColor__0(spx.Color{X_0: r, X_1: g, X_2: b, X_3: a})
	}
	methods["SetPenColor__1"] = (*spx.SpriteImpl).SetPenColor__1
	methods["ChangePenColor"] = (*spx.SpriteImpl).ChangePenColor
	methods["Stamp"] = (*spx.SpriteImpl).Stamp
}
