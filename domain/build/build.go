package build

type Info struct {
	Version string
	Commit  string
	Date    string
}

func (i Info) String() string {
	return i.Version + " (" + i.Commit + ", " + i.Date + ")"
}
