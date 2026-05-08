package build_test

import (
	"strings"
	"testing"

	"github.com/supesu/discord-bot/domain/build"
)

func TestInfo_String(t *testing.T) {
	t.Parallel()
	got := build.Info{Version: "v1", Commit: "abc", Date: "today"}.String()
	for _, sub := range []string{"v1", "abc", "today"} {
		if !strings.Contains(got, sub) {
			t.Errorf("String() %q missing %q", got, sub)
		}
	}
}
