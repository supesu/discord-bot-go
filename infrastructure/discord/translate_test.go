package discord

import (
	"testing"

	"github.com/bwmarrin/discordgo"

	"github.com/supesu/discord-bot/domain/command"
)

func TestToApplicationCommand_BasicAndOptionsAndPerms(t *testing.T) {
	t.Parallel()
	in := command.Spec{
		Name:        "echo",
		Description: "say it back",
		Permissions: 0x10,
		Options: []command.Option{
			{
				Name:        "msg",
				Description: "the text",
				Type:        command.OptionTypeString,
				Required:    true,
				Choices: []command.Choice{
					{Name: "a", Value: "av"},
					{Name: "b", Value: "bv"},
				},
			},
		},
	}
	out := toApplicationCommand(in)
	if out.Name != "echo" || out.Description != "say it back" {
		t.Errorf("base: %+v", out)
	}
	if out.DefaultMemberPermissions == nil || *out.DefaultMemberPermissions != 0x10 {
		t.Errorf("perms: %v", out.DefaultMemberPermissions)
	}
	if len(out.Options) != 1 {
		t.Fatalf("opts len: %d", len(out.Options))
	}
	if out.Options[0].Type != discordgo.ApplicationCommandOptionString {
		t.Errorf("opt type: %v", out.Options[0].Type)
	}
	if !out.Options[0].Required || len(out.Options[0].Choices) != 2 {
		t.Errorf("opt details: %+v", out.Options[0])
	}
}

func TestToApplicationCommand_ZeroPermsMapsToNil(t *testing.T) {
	t.Parallel()
	out := toApplicationCommand(command.Spec{Name: "ping", Description: "p"})
	if out.DefaultMemberPermissions != nil {
		t.Errorf("zero perms should map to nil, got: %v", *out.DefaultMemberPermissions)
	}
}

func TestToOptionType_AllKinds(t *testing.T) {
	t.Parallel()
	cases := map[command.OptionType]discordgo.ApplicationCommandOptionType{
		command.OptionTypeString:  discordgo.ApplicationCommandOptionString,
		command.OptionTypeInteger: discordgo.ApplicationCommandOptionInteger,
		command.OptionTypeBoolean: discordgo.ApplicationCommandOptionBoolean,
		command.OptionTypeNumber:  discordgo.ApplicationCommandOptionNumber,
		command.OptionTypeUser:    discordgo.ApplicationCommandOptionUser,
		command.OptionTypeChannel: discordgo.ApplicationCommandOptionChannel,
	}
	for in, want := range cases {
		if got := toOptionType(in); got != want {
			t.Errorf("toOptionType(%v): got %v want %v", in, got, want)
		}
	}
	if got := toOptionType(command.OptionTypeUnknown); got != 0 {
		t.Errorf("unknown should map to zero, got: %v", got)
	}
}

func TestToOptionValues_TypeRoundtrip(t *testing.T) {
	t.Parallel()
	in := []*discordgo.ApplicationCommandInteractionDataOption{
		{Name: "s", Type: discordgo.ApplicationCommandOptionString, Value: "hi"},
		{Name: "n", Type: discordgo.ApplicationCommandOptionInteger, Value: float64(7)},
		{Name: "b", Type: discordgo.ApplicationCommandOptionBoolean, Value: true},
		{Name: "f", Type: discordgo.ApplicationCommandOptionNumber, Value: 1.5},
		{Name: "u", Type: discordgo.ApplicationCommandOptionUser, Value: "u1"},
		{Name: "c", Type: discordgo.ApplicationCommandOptionChannel, Value: "c1"},
	}
	v := toOptionValues(in)
	if got, ok := v.String("s"); !ok || got != "hi" {
		t.Errorf("String: %q %v", got, ok)
	}
	if got, ok := v.Int("n"); !ok || got != 7 {
		t.Errorf("Int: %d %v", got, ok)
	}
	if got, ok := v.Bool("b"); !ok || !got {
		t.Errorf("Bool: %v %v", got, ok)
	}
	if got, ok := v.Float("f"); !ok || got != 1.5 {
		t.Errorf("Float: %v %v", got, ok)
	}
	if got, ok := v.UserID("u"); !ok || got != "u1" {
		t.Errorf("UserID: %q %v", got, ok)
	}
	if got, ok := v.ChannelID("c"); !ok || got != "c1" {
		t.Errorf("ChannelID: %q %v", got, ok)
	}
}

func TestToOptionValues_Empty(t *testing.T) {
	t.Parallel()
	v := toOptionValues(nil)
	if v.Has("anything") {
		t.Error("empty values shouldn't have any keys")
	}
}

func TestInteractionUserID_Variants(t *testing.T) {
	t.Parallel()
	if got := interactionUserID(nil); got != "" {
		t.Errorf("nil interaction: %q", got)
	}
	if got := interactionUserID(&discordgo.InteractionCreate{}); got != "" {
		t.Errorf("empty interaction: %q", got)
	}
	member := &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{
		Member: &discordgo.Member{User: &discordgo.User{ID: "u1"}},
	}}
	if got := interactionUserID(member); got != "u1" {
		t.Errorf("member: %q", got)
	}
	dm := &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{
		User: &discordgo.User{ID: "u2"},
	}}
	if got := interactionUserID(dm); got != "u2" {
		t.Errorf("dm: %q", got)
	}
}

func TestToInteractionResponse_Embed_Ephemeral(t *testing.T) {
	t.Parallel()
	r := command.Result{
		Content:   "hi",
		Ephemeral: true,
		Embed: &command.Embed{
			Title:       "T",
			Description: "D",
			URL:         "https://example.com",
			Color:       0x123456,
			Fields: []command.EmbedField{
				{Name: "n", Value: "v", Inline: true},
			},
		},
	}
	out := toInteractionResponse(r)
	if out.Type != discordgo.InteractionResponseChannelMessageWithSource {
		t.Errorf("type: %v", out.Type)
	}
	if out.Data.Content != "hi" {
		t.Errorf("content: %q", out.Data.Content)
	}
	if out.Data.Flags != discordgo.MessageFlagsEphemeral {
		t.Errorf("flags: %v", out.Data.Flags)
	}
	if len(out.Data.Embeds) != 1 || out.Data.Embeds[0].Title != "T" {
		t.Errorf("embed: %+v", out.Data.Embeds)
	}
	if len(out.Data.Embeds[0].Fields) != 1 || !out.Data.Embeds[0].Fields[0].Inline {
		t.Errorf("embed fields: %+v", out.Data.Embeds[0].Fields)
	}
}

func TestToInteractionResponse_NoEmbed(t *testing.T) {
	t.Parallel()
	out := toInteractionResponse(command.Result{Content: "plain"})
	if len(out.Data.Embeds) != 0 {
		t.Errorf("expected no embeds: %+v", out.Data.Embeds)
	}
	if out.Data.Flags != 0 {
		t.Errorf("expected no flags, got: %v", out.Data.Flags)
	}
}
