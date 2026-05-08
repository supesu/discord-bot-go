package command

import (
	"context"
	"errors"
	"testing"
)

func TestOptionType_String(t *testing.T) {
	t.Parallel()
	cases := map[OptionType]string{
		OptionTypeString:  "string",
		OptionTypeInteger: "integer",
		OptionTypeBoolean: "boolean",
		OptionTypeNumber:  "number",
		OptionTypeUser:    "user",
		OptionTypeChannel: "channel",
		OptionTypeUnknown: "unknown",
		OptionType(99):    "unknown",
	}
	for in, want := range cases {
		if got := in.String(); got != want {
			t.Errorf("OptionType(%d).String(): got %q want %q", in, got, want)
		}
	}
}

func TestOptionValues_TypedGetters(t *testing.T) {
	t.Parallel()
	o := NewOptionValues(map[string]Value{
		"s": StringValue("hi"),
		"n": IntValue(42),
		"b": BoolValue(true),
		"f": FloatValue(1.5),
		"u": UserValue("u1"),
		"c": ChannelValue("c1"),
	})

	if v, ok := o.String("s"); !ok || v != "hi" {
		t.Errorf("String(s): %q %v", v, ok)
	}
	if v, ok := o.Int("n"); !ok || v != 42 {
		t.Errorf("Int(n): %d %v", v, ok)
	}
	if v, ok := o.Bool("b"); !ok || !v {
		t.Errorf("Bool(b): %v %v", v, ok)
	}
	if v, ok := o.Float("f"); !ok || v != 1.5 {
		t.Errorf("Float(f): %v %v", v, ok)
	}
	if v, ok := o.UserID("u"); !ok || v != "u1" {
		t.Errorf("UserID(u): %q %v", v, ok)
	}
	if v, ok := o.ChannelID("c"); !ok || v != "c1" {
		t.Errorf("ChannelID(c): %q %v", v, ok)
	}
}

func TestOptionValues_TypeMismatchReturnsZero(t *testing.T) {
	t.Parallel()
	o := NewOptionValues(map[string]Value{
		"s": StringValue("hello"),
	})
	if _, ok := o.Int("s"); ok {
		t.Error("Int(s) on a string should return false")
	}
	if _, ok := o.Bool("s"); ok {
		t.Error("Bool(s) on a string should return false")
	}
}

func TestOptionValues_AbsentReturnsZero(t *testing.T) {
	t.Parallel()
	o := NewOptionValues(nil)
	if o.Has("missing") {
		t.Error("Has must be false for absent")
	}
	if _, ok := o.String("missing"); ok {
		t.Error("String must be false for absent")
	}
}

func TestOptionValues_NilMapStillUsable(t *testing.T) {
	t.Parallel()
	o := NewOptionValues(nil)
	if _, ok := o.Int("anything"); ok {
		t.Error("Int on empty must be false")
	}
}

func TestOptionValues_Has(t *testing.T) {
	t.Parallel()
	o := NewOptionValues(map[string]Value{"k": StringValue("")})
	if !o.Has("k") {
		t.Error("Has(k) should be true even with empty value")
	}
}

func TestUserFacingError_Roundtrip(t *testing.T) {
	t.Parallel()
	err := Userf("count=%d", 7)
	if err.Error() != "count=7" {
		t.Errorf("Error(): %q", err.Error())
	}
	ufe, ok := IsUserFacing(err)
	if !ok || ufe.Message != "count=7" {
		t.Errorf("IsUserFacing: %v %v", ufe, ok)
	}
}

func TestIsUserFacing_Wrapped(t *testing.T) {
	t.Parallel()
	wrapped := errors.Join(errors.New("ctx"), Userf("inner"))
	if _, ok := IsUserFacing(wrapped); !ok {
		t.Error("IsUserFacing should walk wrapped chain")
	}
}

func TestIsUserFacing_Plain(t *testing.T) {
	t.Parallel()
	if _, ok := IsUserFacing(errors.New("plain")); ok {
		t.Error("IsUserFacing must be false for plain error")
	}
	if _, ok := IsUserFacing(nil); ok {
		t.Error("IsUserFacing must be false for nil")
	}
}

func TestHandlerFunc_Adapts(t *testing.T) {
	t.Parallel()
	called := false
	var h Handler = HandlerFunc(func(_ context.Context, _ Invocation) (Result, error) {
		called = true
		return Result{Content: "ok"}, nil
	})
	r, err := h.Execute(context.Background(), Invocation{})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if !called {
		t.Error("inner not called")
	}
	if r.Content != "ok" {
		t.Errorf("content: %q", r.Content)
	}
}
