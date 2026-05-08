package discord

import (
	"github.com/bwmarrin/discordgo"

	"github.com/supesu/discord-bot/domain/command"
)

func toApplicationCommand(s command.Spec) *discordgo.ApplicationCommand {
	out := &discordgo.ApplicationCommand{
		Name:        s.Name,
		Description: s.Description,
	}
	if len(s.Options) > 0 {
		out.Options = make([]*discordgo.ApplicationCommandOption, 0, len(s.Options))
		for _, o := range s.Options {
			out.Options = append(out.Options, toApplicationCommandOption(o))
		}
	}
	if s.Permissions != 0 {
		perms := int64(s.Permissions)
		out.DefaultMemberPermissions = &perms
	}
	return out
}

func toApplicationCommandOption(o command.Option) *discordgo.ApplicationCommandOption {
	out := &discordgo.ApplicationCommandOption{
		Name:        o.Name,
		Description: o.Description,
		Type:        toOptionType(o.Type),
		Required:    o.Required,
	}
	if len(o.Choices) > 0 {
		out.Choices = make([]*discordgo.ApplicationCommandOptionChoice, 0, len(o.Choices))
		for _, c := range o.Choices {
			out.Choices = append(out.Choices, &discordgo.ApplicationCommandOptionChoice{
				Name:  c.Name,
				Value: c.Value,
			})
		}
	}
	return out
}

func toOptionType(t command.OptionType) discordgo.ApplicationCommandOptionType {
	switch t {
	case command.OptionTypeString:
		return discordgo.ApplicationCommandOptionString
	case command.OptionTypeInteger:
		return discordgo.ApplicationCommandOptionInteger
	case command.OptionTypeBoolean:
		return discordgo.ApplicationCommandOptionBoolean
	case command.OptionTypeNumber:
		return discordgo.ApplicationCommandOptionNumber
	case command.OptionTypeUser:
		return discordgo.ApplicationCommandOptionUser
	case command.OptionTypeChannel:
		return discordgo.ApplicationCommandOptionChannel
	default:
		return 0
	}
}

func toInvocation(i *discordgo.InteractionCreate) command.Invocation {
	data := i.ApplicationCommandData()
	return command.Invocation{
		UserID:    interactionUserID(i),
		GuildID:   i.GuildID,
		ChannelID: i.ChannelID,
		Options:   toOptionValues(data.Options),
	}
}

func toOptionValues(opts []*discordgo.ApplicationCommandInteractionDataOption) command.OptionValues {
	if len(opts) == 0 {
		return command.NewOptionValues(nil)
	}
	byName := make(map[string]command.Value, len(opts))
	for _, o := range opts {
		v, ok := convertOption(o)
		if !ok {
			continue
		}
		byName[o.Name] = v
	}
	return command.NewOptionValues(byName)
}

func convertOption(o *discordgo.ApplicationCommandInteractionDataOption) (command.Value, bool) {
	switch o.Type {
	case discordgo.ApplicationCommandOptionString:
		return command.StringValue(o.StringValue()), true
	case discordgo.ApplicationCommandOptionInteger:
		return command.IntValue(o.IntValue()), true
	case discordgo.ApplicationCommandOptionBoolean:
		return command.BoolValue(o.BoolValue()), true
	case discordgo.ApplicationCommandOptionNumber:
		return command.FloatValue(o.FloatValue()), true
	case discordgo.ApplicationCommandOptionUser:
		if id, ok := o.Value.(string); ok {
			return command.UserValue(id), true
		}
	case discordgo.ApplicationCommandOptionChannel:
		if id, ok := o.Value.(string); ok {
			return command.ChannelValue(id), true
		}
	}
	return command.Value{}, false
}

func interactionUserID(i *discordgo.InteractionCreate) string {
	if i == nil || i.Interaction == nil {
		return ""
	}
	if i.Member != nil && i.Member.User != nil {
		return i.Member.User.ID
	}
	if i.User != nil {
		return i.User.ID
	}
	return ""
}

func toInteractionResponse(r command.Result) *discordgo.InteractionResponse {
	data := &discordgo.InteractionResponseData{Content: r.Content}
	if r.Embed != nil {
		data.Embeds = []*discordgo.MessageEmbed{embedToWire(r.Embed)}
	}
	if r.Ephemeral {
		data.Flags = discordgo.MessageFlagsEphemeral
	}
	return &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: data,
	}
}

func embedToWire(e *command.Embed) *discordgo.MessageEmbed {
	fields := make([]*discordgo.MessageEmbedField, 0, len(e.Fields))
	for _, f := range e.Fields {
		fields = append(fields, &discordgo.MessageEmbedField{
			Name:   f.Name,
			Value:  f.Value,
			Inline: f.Inline,
		})
	}
	return &discordgo.MessageEmbed{
		Title:       e.Title,
		Description: e.Description,
		URL:         e.URL,
		Color:       e.Color,
		Fields:      fields,
	}
}
