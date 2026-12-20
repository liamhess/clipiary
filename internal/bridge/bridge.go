// Package bridge is the transport between the Go backend and the frontend
// besides Wails' own: the headless backend serves the same bound object over
// a WebSocket (Playwright E2E tests, browser development), so the frontend
// can't tell the two apart.
package bridge

import (
	"context"
	"encoding/json"
	"fmt"
	"go/token"
	"reflect"
)

// Emitter sends an event to the frontend (Wails' event bus, or the Hub).
type Emitter interface {
	Emit(event string, data any)
}

// EmitFunc adapts a function to Emitter.
type EmitFunc func(event string, data any)

// Emit implements Emitter.
func (f EmitFunc) Emit(event string, data any) { f(event, data) }

var (
	errorType   = reflect.TypeFor[error]()
	contextType = reflect.TypeFor[context.Context]()
)

// Dispatch calls api's exported method by name, decoding each JSON arg into
// the parameter's type, as Wails' Call.ByName does. Methods return
// (T, error), error, T or nothing; a first context.Context parameter gets ctx.
func Dispatch(ctx context.Context, api any, method string, args []json.RawMessage) (any, error) {
	m := reflect.ValueOf(api).MethodByName(method)
	if !m.IsValid() || !token.IsExported(method) {
		return nil, fmt.Errorf("unknown method %q", method)
	}
	t := m.Type()
	var in []reflect.Value
	first := 0
	if t.NumIn() > 0 && t.In(0) == contextType {
		in = append(in, reflect.ValueOf(&ctx).Elem())
		first = 1
	}
	if t.IsVariadic() || len(args) != t.NumIn()-first {
		return nil, fmt.Errorf("%s: want %d arguments, got %d", method, t.NumIn()-first, len(args))
	}
	for i, raw := range args {
		v := reflect.New(t.In(first + i))
		if err := json.Unmarshal(raw, v.Interface()); err != nil {
			return nil, fmt.Errorf("%s: argument %d: %w", method, i, err)
		}
		in = append(in, v.Elem())
	}
	var res any
	var err error
	for _, out := range m.Call(in) {
		if out.Type() == errorType {
			if !out.IsNil() {
				err = out.Interface().(error)
			}
			continue
		}
		res = out.Interface()
	}
	return res, err
}
