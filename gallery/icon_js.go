package main

import (
	"syscall/js"

	"github.com/egoist/mygo/ui"
	"github.com/K0itoyuu/fluentui2-mygo/icons"
	"github.com/K0itoyuu/fluentui2-mygo/internal/iconpage"
)

type iconBatch struct {
	ready  chan js.Value
	paths  js.Value
	parsed map[string]*ui.SVG
	failed bool
}

type iconStore map[string]*iconBatch

func (store *iconStore) get(c *ui.Context, style string, index int, name string) (*ui.SVG, bool) {
	if *store == nil {
		*store = make(iconStore)
	}
	key := iconpage.Path(style, index)
	batch := (*store)[key]
	if batch == nil {
		batch = &iconBatch{ready: make(chan js.Value, 1), parsed: make(map[string]*ui.SVG)}
		(*store)[key] = batch
		fetchIcons(c.Services(), key, batch.ready)
	}
	if batch.ready != nil {
		select {
		case paths := <-batch.ready:
			batch.ready = nil
			batch.paths = paths
			batch.failed = paths.Type() != js.TypeObject
		default:
			return nil, false
		}
	}
	if batch.failed {
		return nil, true
	}
	if svg := batch.parsed[name]; svg != nil {
		return svg, false
	}
	path := batch.paths.Get(name)
	if path.Type() != js.TypeString {
		batch.failed = true
		return nil, true
	}
	svg, err := icons.ParsePaths(path.String())
	if err != nil {
		batch.failed = true
		return nil, true
	}
	batch.parsed[name] = svg
	return svg, false
}

func (store iconStore) retry() {
	for key, batch := range store {
		if batch.failed {
			delete(store, key)
		}
	}
}

// Browser callbacks only publish a result; the next build owns the SVG cache.
func fetchIcons(services ui.Services, url string, ready chan<- js.Value) {
	var decode, done, fail js.Func
	finish := func(v js.Value) {
		ready <- v
		decode.Release()
		done.Release()
		fail.Release()
		services.Invalidate()
	}
	decode = js.FuncOf(func(_ js.Value, args []js.Value) any {
		response := args[0]
		if !response.Get("ok").Bool() {
			return js.Null()
		}
		if response.Get("headers").Call("get", "Content-Encoding").String() == "gzip" {
			return response.Call("json")
		}
		stream := js.Global().Get("DecompressionStream")
		if stream.IsUndefined() {
			return js.Null()
		}
		body := response.Get("body").Call("pipeThrough", stream.New("gzip"))
		return js.Global().Get("Response").New(body).Call("json")
	})
	done = js.FuncOf(func(_ js.Value, args []js.Value) any { finish(args[0]); return nil })
	fail = js.FuncOf(func(_ js.Value, args []js.Value) any { finish(js.Null()); return nil })
	js.Global().Call("fetch", url).Call("then", decode).Call("then", done, fail)
}
