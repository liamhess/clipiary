package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

type api struct{ got string }

func (a *api) Echo(s string) string                  { a.got = s; return s }
func (a *api) Fail() error                           { return errors.New("boom") }
func (a *api) Both(n int) (int, error)               { return n * 2, nil }
func (a *api) Ctx(ctx context.Context, s string) int { return len(s) }
func (a *api) unexported()                           {}

func TestDispatch(t *testing.T) {
	a := &api{}
	raw := func(v any) json.RawMessage { b, _ := json.Marshal(v); return b }
	if res, err := Dispatch(context.Background(), a, "Echo", []json.RawMessage{raw("hi")}); err != nil || res != "hi" || a.got != "hi" {
		t.Fatalf("Echo: %v %v", res, err)
	}
	if _, err := Dispatch(context.Background(), a, "Fail", nil); err == nil || err.Error() != "boom" {
		t.Fatalf("Fail: %v", err)
	}
	if res, err := Dispatch(context.Background(), a, "Both", []json.RawMessage{raw(21)}); err != nil || res != 42 {
		t.Fatalf("Both: %v %v", res, err)
	}
	if res, err := Dispatch(context.Background(), a, "Ctx", []json.RawMessage{raw("abc")}); err != nil || res != 3 {
		t.Fatalf("Ctx: %v %v", res, err)
	}
	for _, m := range []string{"Nope", "unexported"} {
		if _, err := Dispatch(context.Background(), a, m, nil); err == nil {
			t.Errorf("%s: no error", m)
		}
	}
	if _, err := Dispatch(context.Background(), a, "Echo", nil); err == nil {
		t.Error("Echo without args: no error")
	}
	if _, err := Dispatch(context.Background(), a, "Both", []json.RawMessage{raw("x")}); err == nil {
		t.Error("Both with a string: no error")
	}
}
