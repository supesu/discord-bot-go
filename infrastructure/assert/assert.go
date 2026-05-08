package assert

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"sync/atomic"
)

const ExitCode = 2

//nolint:gochecknoglobals
var (
	exitFn atomic.Pointer[func(int)]
	writer atomic.Pointer[io.Writer]
)

func init() { //nolint:gochecknoinits
	defaultExit := func(code int) { os.Exit(code) }
	exitFn.Store(&defaultExit)

	var defaultWriter io.Writer = os.Stderr
	writer.Store(&defaultWriter)
}

func SetExit(fn func(int)) func(int) {
	prev := exitFn.Swap(&fn)
	return *prev
}

func SetWriter(w io.Writer) io.Writer {
	prev := writer.Swap(&w)
	return *prev
}

func True(cond bool, format string, args ...any) {
	if cond {
		return
	}
	fail("True", format, args)
}

func False(cond bool, format string, args ...any) {
	if !cond {
		return
	}
	fail("False", format, args)
}

func Equal[T comparable](got, want T, format string, args ...any) {
	if got == want {
		return
	}
	fail(fmt.Sprintf("Equal (got=%v want=%v)", got, want), format, args)
}

func NotNil(v any, format string, args ...any) {
	if v != nil {
		return
	}
	fail("NotNil", format, args)
}

func NotEmpty(s, format string, args ...any) {
	if s != "" {
		return
	}
	fail("NotEmpty", format, args)
}

func InRange[T int | int32 | int64 | uint | uint32 | uint64 | float64](v, lo, hi T, format string, args ...any) {
	if v >= lo && v <= hi {
		return
	}
	fail(fmt.Sprintf("InRange (v=%v lo=%v hi=%v)", v, lo, hi), format, args)
}

func fail(kind, format string, args []any) {
	file, line := callerSite(3)
	msg := kind
	if format != "" {
		msg = kind + ": " + fmt.Sprintf(format, args...)
	}
	w := *writer.Load()
	fmt.Fprintf(w, "ASSERTION FAILED %s:%d %s\n", file, line, msg)
	exit := *exitFn.Load()
	exit(ExitCode)
}

func callerSite(skip int) (file string, line int) {
	_, f, l, ok := runtime.Caller(skip)
	if !ok {
		return "?", 0
	}
	return f, l
}
