package assert_test

import (
	"bytes"
	"strings"
	"sync"
	"testing"

	"github.com/supesu/discord-bot/infrastructure/assert"
)

type capture struct {
	mu     sync.Mutex
	buf    bytes.Buffer
	exited int
	fired  bool
}

func install(t *testing.T) *capture {
	t.Helper()
	c := &capture{}
	prevExit := assert.SetExit(func(code int) {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.exited = code
		c.fired = true
	})
	prevWriter := assert.SetWriter(&c.buf)
	t.Cleanup(func() {
		assert.SetExit(prevExit)
		assert.SetWriter(prevWriter)
	})
	return c
}

func (c *capture) state() (fired bool, code int, msg string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.fired, c.exited, c.buf.String()
}

func TestTrue_Pass(t *testing.T) {
	t.Parallel()
	c := install(t)
	assert.True(true, "")
	if fired, _, _ := c.state(); fired {
		t.Fatal("True(true) must not fire")
	}
}

func TestTrue_Fail(t *testing.T) {
	c := install(t)
	assert.True(false, "x=%d", 1)
	fired, code, msg := c.state()
	if !fired {
		t.Fatal("True(false) must fire")
	}
	if code != assert.ExitCode {
		t.Errorf("code: got %d want %d", code, assert.ExitCode)
	}
	if !strings.Contains(msg, "True") || !strings.Contains(msg, "x=1") {
		t.Errorf("msg missing parts: %q", msg)
	}
	if !strings.Contains(msg, "ASSERTION FAILED") {
		t.Errorf("msg missing prefix: %q", msg)
	}
}

func TestFalse_Fail(t *testing.T) {
	c := install(t)
	assert.False(true, "")
	if fired, _, msg := c.state(); !fired || !strings.Contains(msg, "False") {
		t.Errorf("False(true) must fire; msg=%q", msg)
	}
}

func TestEqual_Pass(t *testing.T) {
	t.Parallel()
	c := install(t)
	assert.Equal(7, 7, "")
	if fired, _, _ := c.state(); fired {
		t.Fatal("Equal(7,7) must not fire")
	}
}

func TestEqual_Fail(t *testing.T) {
	c := install(t)
	assert.Equal("a", "b", "ctx=%s", "x")
	fired, _, msg := c.state()
	if !fired {
		t.Fatal("Equal must fire")
	}
	if !strings.Contains(msg, "got=a") || !strings.Contains(msg, "want=b") {
		t.Errorf("missing values: %q", msg)
	}
	if !strings.Contains(msg, "ctx=x") {
		t.Errorf("missing user format: %q", msg)
	}
}

func TestNotNil(t *testing.T) {
	c := install(t)
	assert.NotNil("x", "")
	if fired, _, _ := c.state(); fired {
		t.Fatal("NotNil(\"x\") must not fire")
	}
	assert.NotNil(nil, "needed")
	if fired, _, msg := c.state(); !fired || !strings.Contains(msg, "NotNil") {
		t.Errorf("NotNil(nil) must fire; msg=%q", msg)
	}
}

func TestNotEmpty(t *testing.T) {
	c := install(t)
	assert.NotEmpty("ok", "")
	if fired, _, _ := c.state(); fired {
		t.Fatal("NotEmpty(\"ok\") must not fire")
	}
	assert.NotEmpty("", "name")
	if fired, _, msg := c.state(); !fired || !strings.Contains(msg, "NotEmpty") {
		t.Errorf("NotEmpty(\"\") must fire; msg=%q", msg)
	}
}

func TestInRange(t *testing.T) {
	c := install(t)
	assert.InRange(5, 1, 10, "")
	if fired, _, _ := c.state(); fired {
		t.Fatal("InRange(5,1,10) must not fire")
	}
	assert.InRange(11, 1, 10, "")
	if fired, _, msg := c.state(); !fired || !strings.Contains(msg, "InRange") {
		t.Errorf("InRange(11,1,10) must fire; msg=%q", msg)
	}
}
