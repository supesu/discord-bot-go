package command

type Spec struct {
	Name        string
	Description string
	Options     []Option
	Permissions Permission
}

type Permission int64

type Option struct {
	Name        string
	Description string
	Type        OptionType
	Required    bool
	Choices     []Choice
}

type OptionType uint8

const (
	OptionTypeUnknown OptionType = iota
	OptionTypeString
	OptionTypeInteger
	OptionTypeBoolean
	OptionTypeNumber
	OptionTypeUser
	OptionTypeChannel
)

func (t OptionType) String() string {
	switch t {
	case OptionTypeString:
		return "string"
	case OptionTypeInteger:
		return "integer"
	case OptionTypeBoolean:
		return "boolean"
	case OptionTypeNumber:
		return "number"
	case OptionTypeUser:
		return "user"
	case OptionTypeChannel:
		return "channel"
	default:
		return "unknown"
	}
}

type Choice struct {
	Name  string
	Value any
}
