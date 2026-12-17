package ispx

import (
	"context"

	"github.com/goplus/spx/v4"
	"github.com/goplus/spx/v4/internal/engine"
)

func (g *scriptGame) ReadVariables(read func(string, string) string) func() {
	g.monitor = read
	return func() { g.monitor = nil }
}

func (g *scriptGame) sleep(seconds float64, resume func()) func() {
	engine.Go(&g.Game, func(_ context.Context, _ any) { g.Wait(seconds); resume() })
	return nil
}

func (g *scriptGame) Broadcast(msg string, v any) {
	engine.Go(&g.Game, func(_ context.Context, _ any) { g.Broadcast__1(msg, v) })
}

func (g *scriptGame) broadcastAndWait(msg string, v any, resume func()) func() {
	engine.Go(&g.Game, func(_ context.Context, _ any) {
		g.BroadcastAndWait__1(msg, v)
		resume()
	})
	return nil
}

func (s *scriptSprite) touchStart(names []string, f func(*scriptSprite)) func() {
	s.OnTouchStart__3(names, func(other spx.Sprite) {
		if target, ok := other.(*scriptSprite); ok {
			f(target)
		}
	})
	return nil
}

func (s *scriptSprite) removeClone(resume func()) func() {
	engine.Go(&s.owner.Game, func(_ context.Context, _ any) {
		s.DeleteThisClone()
		resume()
	})
	return nil
}

func (s *scriptSprite) Parent() *scriptSprite { return s.source }

// SPX copies the prototype and runs its Main before publishing the clone.
// Keep the creator parked until Main has bound an independent guest object.
func (s *scriptSprite) clone(data any, resume func()) func() {
	engine.Go(&s.SpriteImpl, func(_ context.Context, _ any) {
		previous := s.source
		s.source = s
		defer func() { s.source = previous }()
		s.Clone__1(data)
		resume()
	})
	return nil
}

// Async callbacks return to JS at their first suspension. Keep the SPX
// receiver alive until the guest has actually completed, so the engine's
// BroadcastAndWait also covers handlers spanning multiple frames.
func (g *scriptGame) listen(s *scriptSprite, name string, all bool, receive func(int, string, any)) func() {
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

func (g *scriptGame) MessageDone(id int) {
	if done := g.messages[id]; done != nil {
		delete(g.messages, id)
		close(done)
	}
}
