package ispx

import (
	"context"

	"github.com/goplus/spx/v4"
	"github.com/goplus/spx/v4/internal/engine"
	"github.com/xgo-dev/llgo/interp"
)

func (g *scriptGame) bindEvents(pkg *interp.HostPackage) {
	f := pkg.Funcs
	f["ReadVariables"] = func(read func(string, string) string) func() {
		g.monitor = read
		return func() { g.monitor = nil }
	}
	f["ShowVar"] = g.ShowVar
	f["HideVar"] = g.HideVar
	f["Sleep"] = interp.Await(func(seconds float64, resume func()) func() {
		engine.Go(&g.Game, func(_ context.Context, _ any) { g.Wait(seconds); resume() })
		return nil
	})
	f["Broadcast"] = func(msg string, v any) {
		engine.Go(&g.Game, func(_ context.Context, _ any) { g.Broadcast__1(msg, v) })
	}
	f["BroadcastAndWait"] = interp.Await(func(msg string, v any, resume func()) func() {
		engine.Go(&g.Game, func(_ context.Context, _ any) {
			g.BroadcastAndWait__1(msg, v)
			resume()
		})
		return nil
	})
	f["MessageDone"] = g.messageDone
	f["Listen"] = interp.Async(g.listen)
	f["StageClick"] = interp.Async(func(f func()) func() { g.OnClick(f); return nil })

	m := pkg.Objects["Actor"].Methods
	m["Parent"] = func(s *spx.SpriteImpl) *spx.SpriteImpl { return g.actors[s].source }
	m["CloneWith"] = interp.Await(g.clone)
	m["OnCloned__0"] = interp.Async(func(s *spx.SpriteImpl, f func()) func() { s.OnCloned__0(f); return nil })
	m["OnCloned__1"] = interp.Async(func(s *spx.SpriteImpl, f func(any)) func() { s.OnCloned__1(f); return nil })
	m["OnClick"] = interp.Async(func(s *spx.SpriteImpl, f func()) func() { s.OnClick(f); return nil })
	m["TouchStart"] = interp.Async(func(s *spx.SpriteImpl, names []string, f func(*spx.SpriteImpl)) func() {
		s.OnTouchStart__3(names, func(other spx.Sprite) {
			if target, ok := other.(*scriptSprite); ok {
				f(&target.SpriteImpl)
			}
		})
		return nil
	})
	m["RemoveClone"] = interp.Await(func(s *spx.SpriteImpl, resume func()) func() {
		engine.Go(&g.Game, func(_ context.Context, _ any) {
			if s.IsCloned() {
				s.DeleteThisClone()
				delete(g.actors, s)
			}
			resume()
		})
		return nil
	})
	m["ShowVar"] = (*spx.SpriteImpl).ShowVar
	m["HideVar"] = (*spx.SpriteImpl).HideVar
}

// SPX copies the prototype and runs its Main before publishing the clone.
// Keep the creator parked until Main has bound an independent guest object.
func (g *scriptGame) clone(s *spx.SpriteImpl, data any, resume func()) func() {
	engine.Go(s, func(_ context.Context, _ any) {
		owner := g.actors[s]
		if owner != nil {
			previous := owner.source
			owner.source = s
			defer func() { owner.source = previous }()
			s.Clone__1(data)
		}
		resume()
	})
	return nil
}

// Async callbacks return to JS at their first suspension. Keep the SPX
// receiver alive until the guest has actually completed, so the engine's
// BroadcastAndWait also covers handlers spanning multiple frames.
func (g *scriptGame) listen(s *spx.SpriteImpl, name string, all bool, receive func(int, string, any)) func() {
	var target interface {
		OnMsg__0(func(string, any))
		OnMsg__1(string, func())
	} = &g.Game
	if s != nil {
		target = s
	}
	dispatch := func(msg string, data any) {
		g.nextMessage++
		id := g.nextMessage
		done := make(chan struct{})
		g.messages[id] = done
		defer delete(g.messages, id)
		receive(id, msg, data)
		select {
		case <-done:
		default:
			engine.WaitForChan(done)
		}
	}
	if all {
		target.OnMsg__0(dispatch)
	} else {
		target.OnMsg__1(name, func() { dispatch(name, nil) })
	}
	return nil
}

func (g *scriptGame) messageDone(id int) {
	if done := g.messages[id]; done != nil {
		delete(g.messages, id)
		close(done)
	}
}
