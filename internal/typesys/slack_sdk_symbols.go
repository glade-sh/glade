package typesys

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
)

// Salesforce's Slack SDK guides show each dispatcher subclass overriding
// invoke and each event subtype being read through Slack.Event.
// https://developer.salesforce.com/docs/platform/salesforce-slack-sdk/guide/apex_ref_dispatchers.html
// https://developer.salesforce.com/docs/platform/salesforce-slack-sdk/guide/events_examples.html
var slackSDKSymbolOverlays = []StandardSymbolSpec{
	slackDispatcherSymbol("Slack.ActionDispatcher", "Map<String,Object>"),
	slackDispatcherSymbol("Slack.EventDispatcher", "Slack.EventParameters"),
	slackDispatcherSymbol("Slack.ShortcutDispatcher", "Slack.ShortcutParameters"),
	slackDispatcherSymbol("Slack.SlashCommandDispatcher", "Slack.SlashCommandParameters"),
	{Name: "Slack.ModalHandler", Kind: apexast.DeclarationInterface, ReplaceConstructors: true},
	{Name: "Slack.RunnableHandler", Kind: apexast.DeclarationInterface, ReplaceConstructors: true},
	{Name: "Slack.AppHomeOpenedEvent", SuperClass: "Slack.Event"},
	{Name: "Slack.ChannelRenameEvent", SuperClass: "Slack.Event"},
	{Name: "Slack.GroupRenameEvent", SuperClass: "Slack.Event"},
	{Name: "Slack.ReactionAddedEvent", SuperClass: "Slack.Event"},
	{Name: "Slack.ReactionRemovedEvent", SuperClass: "Slack.Event"},
}

func slackDispatcherSymbol(name, parameters string) StandardSymbolSpec {
	return StandardSymbolSpec{
		Name:      name,
		Modifiers: []string{"virtual"},
		Methods: []StandardMethodSpec{{
			Name:       "invoke",
			ReturnType: "Slack.ActionHandler",
			Modifiers:  []string{"virtual"},
			ParameterSpecs: []StandardParameterSpec{
				{Name: "parameters", Type: parameters},
				{Name: "context", Type: "Slack.RequestContext"},
			},
		}},
	}
}

// https://developer.salesforce.com/docs/platform/salesforce-slack-sdk/guide/test_override.html
func slackClientMockSymbolOverlays() []StandardSymbolSpec {
	overlays := make([]StandardSymbolSpec, 0, 3)
	for _, spec := range systemStubSymbolSpecs {
		switch spec.Name {
		case "Slack.AppClientMock", "Slack.BotClientMock", "Slack.UserClientMock":
			overlay := StandardSymbolSpec{Name: spec.Name, Modifiers: []string{"virtual"}}
			for _, method := range spec.Methods {
				if len(method.ParameterSpecs) == 1 && strings.HasSuffix(method.ParameterSpecs[0].Type, "Request") {
					method.Modifiers = []string{"virtual"}
					overlay.Methods = append(overlay.Methods, method)
				}
			}
			overlays = append(overlays, overlay)
		}
	}
	return overlays
}
