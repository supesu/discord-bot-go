package command

type Result struct {
	Content   string
	Embed     *Embed
	Ephemeral bool
}

type Embed struct {
	Title       string
	Description string
	URL         string
	Color       int
	Fields      []EmbedField
}

type EmbedField struct {
	Name   string
	Value  string
	Inline bool
}
