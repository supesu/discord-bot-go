package buildinfo_test

import (
	"testing"

	"github.com/supesu/discord-bot/infrastructure/buildinfo"
)

func TestGet_DefaultsAreDev(t *testing.T) {
	t.Parallel()
	info := buildinfo.Get()
	if info.Version != "dev" || info.Commit != "dev" || info.Date != "dev" {
		t.Errorf("expected dev defaults, got: %+v", info)
	}
}
