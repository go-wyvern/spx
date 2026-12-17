package ispx

import (
	"context"
	"fmt"
	"reflect"

	"github.com/goplus/spx/v4"
	"github.com/goplus/spx/v4/internal/engine"
	"github.com/xgo-dev/llgo/interp"
)

// Register the guest facade under a sibling of SPX's real packages. Registering
// the root module would hide its shared pure-Go code from the guest compiler.
const guestPath = "github.com/goplus/spx/v4/llgo"

// Use the same declarations to generate guest stubs and to dispatch calls.
// Only the explicitly listed methods are visible to a script.
func (g *scriptGame) hostPackage() interp.HostPackage {
	pkg := g.basePackage()
	pkg.Path = guestPath
	g.bindSprites(&pkg)
	g.bindEvents(&pkg)
	return pkg
}

// Keep the original import path and signatures for saved 3.7.7 images.
func (g *scriptGame) basePackage() interp.HostPackage {
	return interp.HostPackage{
		Path: "github.com/goplus/spx/v4", Name: "spx",
		Types: map[string]reflect.Type{"Key": reflect.TypeFor[spx.Key]()},
		Funcs: map[string]any{
			"Launch":        g.launch,
			"WaitNextFrame": interp.Await(g.waitNextFrame),
			"DeltaTime":     spx.DeltaTime,
			"StageStart": interp.Async(func(f func()) func() {
				g.OnStart(f)
				return nil
			}),
			"StageKey": interp.Async(func(k spx.Key, f func()) func() {
				g.OnKey__0(k, f)
				return nil
			}),
		},
		Objects: map[string]interp.HostObject{
			"Actor": {
				Type: reflect.TypeFor[*spx.SpriteImpl](),
				Methods: map[string]any{
					"Say__0":     (*spx.SpriteImpl).Say__0,
					"Xpos":       (*spx.SpriteImpl).Xpos,
					"Ypos":       (*spx.SpriteImpl).Ypos,
					"SetXYpos":   (*spx.SpriteImpl).SetXYpos,
					"SetXpos":    (*spx.SpriteImpl).SetXpos,
					"SetYpos":    (*spx.SpriteImpl).SetYpos,
					"ChangeXpos": (*spx.SpriteImpl).ChangeXpos,
					"ChangeYpos": (*spx.SpriteImpl).ChangeYpos,
					"OnStart": interp.Async(func(s *spx.SpriteImpl, f func()) func() {
						s.OnStart(f)
						return nil
					}),
					"OnKey__0": interp.Async(func(s *spx.SpriteImpl, k spx.Key, f func()) func() {
						s.OnKey__0(k, f)
						return nil
					}),
				},
			},
		},
	}
}

type scriptGame struct {
	spx.Game
	actors      map[*spx.SpriteImpl]*scriptSprite
	monitor     func(string, string) string
	messages    map[int]chan struct{}
	nextMessage int
	entry       func()
	sprite      func(string, *spx.SpriteImpl)
	cancel      context.CancelFunc
	stopped     chan struct{}
	err         error
}

type scriptSprite struct {
	spx.SpriteImpl
	*scriptGame
	class  string
	source *spx.SpriteImpl
}

func (s *scriptSprite) SPXClassName() string { return s.class }
func (s *scriptSprite) Main() {
	s.actors[&s.SpriteImpl] = s
	s.sprite(s.Name(), &s.SpriteImpl)
}
func (g *scriptGame) actorSprite(a *spx.SpriteImpl) *scriptSprite { return g.actors[a] }
func (g *scriptGame) SPXMonitorValue(target, name string) string {
	if g.monitor == nil {
		return ""
	}
	return g.monitor(target, name)
}
func (g *scriptGame) MainEntry() { g.entry() }

// The engine owns the registration order. It calls MainEntry and then each
// active sprite's Main during bootstrap, before dispatching OnStart.
func (g *scriptGame) launch(names []string, entry func(), sprite func(string, *spx.SpriteImpl)) func() {
	if g.stopped != nil {
		panic("ispx: game already started")
	}
	g.actors = make(map[*spx.SpriteImpl]*scriptSprite)
	g.messages = make(map[int]chan struct{})
	g.entry, g.sprite = entry, sprite
	g.stopped = make(chan struct{})
	prototypes := make([]spx.Sprite, len(names))
	for i, name := range names {
		prototypes[i] = &scriptSprite{class: name}
	}
	// Engine startup runs until teardown. Return to the guest immediately.
	go func() {
		defer g.cancel()
		defer close(g.stopped)
		defer func() {
			if v := recover(); v != nil {
				g.err = fmt.Errorf("ispx: engine startup: %v", v)
			}
		}()
		spx.XGot_Game_Main(g, prototypes...)
	}()
	return nil
}

// A JS host call cannot block. Park an engine-managed coroutine and resume
// the guest once SPX has advanced the frame, including its actual delta.
func (g *scriptGame) waitNextFrame(resume func(float64)) func() {
	engine.Go(&g.Game, func(ctx context.Context, _ any) {
		delta := g.WaitNextFrame()
		if ctx.Err() == nil {
			resume(delta)
		}
	})
	return nil
}
