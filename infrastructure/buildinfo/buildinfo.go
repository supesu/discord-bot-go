package buildinfo

import "github.com/supesu/discord-bot/domain/build"

//nolint:gochecknoglobals
var (
	Version = "dev"
	Commit  = "dev"
	Date    = "dev"
)

func Get() build.Info {
	return build.Info{Version: Version, Commit: Commit, Date: Date}
}
