package command

type Invocation struct {
	UserID    string
	GuildID   string
	ChannelID string
	Options   OptionValues
}

type OptionValues struct {
	byName map[string]Value
}

func NewOptionValues(byName map[string]Value) OptionValues {
	if byName == nil {
		byName = make(map[string]Value)
	}
	return OptionValues{byName: byName}
}

func (o OptionValues) Has(name string) bool {
	_, ok := o.byName[name]
	return ok
}

func (o OptionValues) String(name string) (value string, ok bool) {
	v, present := o.byName[name]
	if !present || v.Type != OptionTypeString {
		return "", false
	}
	return v.StringV, true
}

func (o OptionValues) Int(name string) (value int64, ok bool) {
	v, present := o.byName[name]
	if !present || v.Type != OptionTypeInteger {
		return 0, false
	}
	return v.IntV, true
}

func (o OptionValues) Bool(name string) (value, ok bool) {
	v, present := o.byName[name]
	if !present || v.Type != OptionTypeBoolean {
		return false, false
	}
	return v.BoolV, true
}

func (o OptionValues) Float(name string) (value float64, ok bool) {
	v, present := o.byName[name]
	if !present || v.Type != OptionTypeNumber {
		return 0, false
	}
	return v.FloatV, true
}

func (o OptionValues) UserID(name string) (value string, ok bool) {
	v, present := o.byName[name]
	if !present || v.Type != OptionTypeUser {
		return "", false
	}
	return v.SnowflakeV, true
}

func (o OptionValues) ChannelID(name string) (value string, ok bool) {
	v, present := o.byName[name]
	if !present || v.Type != OptionTypeChannel {
		return "", false
	}
	return v.SnowflakeV, true
}

type Value struct {
	Type       OptionType
	StringV    string
	IntV       int64
	BoolV      bool
	FloatV     float64
	SnowflakeV string
}

func StringValue(v string) Value { return Value{Type: OptionTypeString, StringV: v} }
func IntValue(v int64) Value     { return Value{Type: OptionTypeInteger, IntV: v} }
func BoolValue(v bool) Value     { return Value{Type: OptionTypeBoolean, BoolV: v} }
func FloatValue(v float64) Value { return Value{Type: OptionTypeNumber, FloatV: v} }
func UserValue(id string) Value  { return Value{Type: OptionTypeUser, SnowflakeV: id} }
func ChannelValue(id string) Value {
	return Value{Type: OptionTypeChannel, SnowflakeV: id}
}
