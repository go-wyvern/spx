package ispx

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/goplus/spx/v4"
	"github.com/goplus/spx/v4/internal/engine"
	"github.com/xgo-dev/llgo/interp"
)

const (
	spxPath   = "github.com/goplus/spx/v4"
	guestPath = spxPath + "/llgo"
)

// Link the same public method sets at build and run time. Only the
// scheduler and special callback lifetimes need explicit calling modes.
func (g *scriptGame) link(c *interp.Context, source []byte) error {
	pkg := interp.HostPackage{
		Path: guestPath, Name: "spx", Source: source, Adapt: g.adapt,
		Types: map[string]reflect.Type{
			"Key":           reflect.TypeFor[spx.Key](),
			"EffectKind":    reflect.TypeFor[spx.EffectKind](),
			"SwitchAction":  reflect.TypeOf(spx.Next),
			"SpecialObject": reflect.TypeOf(spx.Mouse),
			"PenColorParam": reflect.TypeFor[spx.PenColorParam](),
		},
		Funcs: map[string]any{
			"DeltaTime":        spx.DeltaTime,
			"WaitNextFrame":    interp.Await(g.waitNextFrame),
			"BroadcastAndWait": interp.Await(g.broadcastAndWait),
			"Listen":           interp.Async(g.listen),
		},
		Objects: map[string]interp.HostObject{
			"Actor": {
				Type: reflect.TypeFor[*scriptSprite](),
				Methods: map[string]any{
					"CloneWith":   interp.Await((*scriptSprite).clone),
					"RemoveClone": interp.Await((*scriptSprite).removeClone),
					"TouchStart":  interp.Async((*scriptSprite).touchStart),
				},
			},
		},
	}
	if source != nil {
		pkg.ImportPath = spxPath
		return c.LinkPackage(pkg, g)
	}
	// Only previously compiled images call these names.
	pkg.Funcs["Sleep"] = interp.Await(g.sleep)
	pkg.Funcs["StageStart"] = interp.Async(func(f func()) func() { g.OnStart(f); return nil })
	pkg.Funcs["StageClick"] = interp.Async(func(f func()) func() { g.OnClick(f); return nil })
	pkg.Funcs["StageKey"] = interp.Async(func(k spx.Key, f func()) func() { g.OnKey__0(k, f); return nil })
	if err := c.LinkPackage(pkg, g); err != nil {
		return err
	}
	pkg.Path = spxPath
	return c.LinkPackage(pkg, g)
}

// Blocking calls run on the engine scheduler. The guest sees the original
// signature and yields until the engine has finished the operation.
func (g *scriptGame) adapt(name string, method any) any {
	base, _, _ := strings.Cut(strings.TrimPrefix(name, "Actor."), "__")
	switch {
	case name == "MainEntry", name == "Actor.Main", strings.HasPrefix(base, "SPX"):
		return nil // engine lifecycle
	case base == "Wait":
		return interp.Await(g.sleep)
	case strings.HasSuffix(base, "AndWait"), base == "Ask",
		base == "Step", base == "StepTo", base == "Turn", base == "TurnTo",
		base == "Glide", base == "GlideToXYpos", base == "GlideToTarget",
		name == "Actor.Say__1", name == "Actor.Think__1", base == "SayWith", base == "ThinkWith":
		return g.awaitAction(method)
	}
	return method
}

func (g *scriptGame) awaitAction(method any) any {
	fn := reflect.ValueOf(method)
	t := fn.Type()
	if t.NumOut() != 0 || t.IsVariadic() {
		return nil
	}
	done := reflect.TypeFor[func()]()
	in := make([]reflect.Type, t.NumIn()+1)
	for i := range t.NumIn() {
		in[i] = t.In(i)
	}
	in[t.NumIn()] = done
	reg := reflect.FuncOf(in, []reflect.Type{done}, false)
	return interp.Await(reflect.MakeFunc(reg, func(args []reflect.Value) []reflect.Value {
		var owner any = &g.Game
		if t.NumIn() > 0 && t.In(0) == reflect.TypeFor[*scriptSprite]() {
			owner = &args[0].Interface().(*scriptSprite).SpriteImpl
		}
		engine.Go(owner, func(ctx context.Context, _ any) {
			fn.Call(args[:t.NumIn()])
			if ctx.Err() == nil {
				args[t.NumIn()].Call(nil)
			}
		})
		return []reflect.Value{reflect.Zero(done)}
	}).Interface())
}

type scriptGame struct {
	spx.Game
	monitor     func(string, string) string
	messages    map[int]chan struct{}
	nextMessage int
	entry       func()
	sprite      func(string, *scriptSprite)
	cancel      context.CancelFunc
	stopped     chan struct{}
	err         error
}

type scriptSprite struct {
	spx.SpriteImpl
	owner  *scriptGame
	class  string
	source *scriptSprite
}

func (s *scriptSprite) SPXClassName() string { return s.class }
func (s *scriptSprite) Main() {
	s.owner.sprite(s.Name(), s)
}
func (g *scriptGame) SPXMonitorValue(target, name string) string {
	if g.monitor == nil {
		return ""
	}
	return g.monitor(target, name)
}
func (g *scriptGame) MainEntry() { g.entry() }

// The engine owns the registration order. It calls MainEntry and then each
// active sprite's Main during bootstrap, before dispatching OnStart.
func (g *scriptGame) Launch(names []string, entry func(), sprite func(string, *scriptSprite)) func() {
	if g.stopped != nil {
		panic("ispx: game already started")
	}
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
