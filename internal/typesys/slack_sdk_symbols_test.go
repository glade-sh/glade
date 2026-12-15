package typesys

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
)

func TestSlackSDKDispatcherPlatformSymbols(t *testing.T) {
	symbols := StandardPlatformSymbols()
	for _, want := range []struct {
		name       string
		parameters string
	}{
		{"Slack.ActionDispatcher", "Map<String,Object>"},
		{"Slack.EventDispatcher", "Slack.EventParameters"},
		{"Slack.ShortcutDispatcher", "Slack.ShortcutParameters"},
		{"Slack.SlashCommandDispatcher", "Slack.SlashCommandParameters"},
	} {
		dispatcher := requireStandardSymbol(t, symbols, want.name)
		if !slices.Contains(dispatcher.Modifiers, "virtual") {
			t.Fatalf("%s modifiers = %v, want virtual", want.name, dispatcher.Modifiers)
		}
		params := []string{want.parameters, "Slack.RequestContext"}
		requireStandardMethodReturn(t, dispatcher, "invoke", params, "Slack.ActionHandler", false)
		if !slices.ContainsFunc(dispatcher.Members, func(m MemberSymbol) bool {
			return m.Name == "invoke" && standardMemberParamsEqual(m, params) && memberHasModifier(m, "virtual")
		}) {
			t.Fatalf("%s.invoke is not overridable", want.name)
		}
	}
	for _, name := range []string{"Slack.ModalHandler", "Slack.RunnableHandler"} {
		handler := requireStandardSymbol(t, symbols, name)
		if handler.Kind != apexast.DeclarationInterface {
			t.Fatalf("%s kind = %q, want interface", name, handler.Kind)
		}
	}
	for _, name := range []string{"AppHomeOpenedEvent", "ChannelRenameEvent", "GroupRenameEvent", "ReactionAddedEvent", "ReactionRemovedEvent"} {
		event := requireStandardSymbol(t, symbols, "Slack."+name)
		if event.SuperClass != "Slack.Event" {
			t.Fatalf("%s superclass = %q, want Slack.Event", name, event.SuperClass)
		}
	}
}
