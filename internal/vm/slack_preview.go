package vm

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/slacklocal"
)

// LocalSlackApps lists the project apps available to the preview transport.
func (vm *VM) LocalSlackApps() []slacklocal.App {
	names := vm.slackCatalog.AppNames()
	apps := make([]slacklocal.App, 0, len(names))
	for _, name := range names {
		if app, found := vm.slackCatalog.App(name); found {
			apps = append(apps, *app)
		}
	}
	return apps
}

// DispatchLocalSlack uses the same action dispatcher and view renderer as
// Slack.TestHarness. The server commits the staged org only after this returns.
func (vm *VM) DispatchLocalSlack(state *slacklocal.Session, appName string, action slacklocal.Interaction) error {
	defer vm.BeginReportTransaction()()
	if state == nil {
		return fmt.Errorf("a local Slack session is required")
	}
	app, found := vm.slackCatalog.App(appName)
	if !found {
		return fmt.Errorf("Slack app %q is not in the current project", appName)
	}
	session, _ := state.Runtime.(Value)
	if session.Kind == ValueObject {
		session = cloneValueDetachedPreserveRefs(session)
	} else {
		slack := newSlackState()
		session = newSlackSession(slack, slack.Fields["defaultUser"], slack.Fields["defaultChannel"])
	}
	vm.slackViewOwner(session)
	channel := slackOpenChannel(session)
	modal := slackTopModal(session)
	message := slackFindMessage(channel, action.MessageID)
	result := &Result{}
	var err error
	switch action.Kind {
	case "command", "globalShortcut", "messageShortcut", "home":
		err = vm.slackDispatch(session, app, action.Kind, action.Name, action.Text, message, Null, result)
	case "post":
		if strings.TrimSpace(action.Text) == "" {
			return fmt.Errorf("Slack messages cannot be empty")
		}
		slackPostMessage(session, channel, action.Text)
	case "react":
		err = vm.slackToggleReaction(session, message, action.Reaction, app, result)
	case "button", "lookup", "submit", "close":
		err = vm.slackPreviewComponentAction(session, modal, message, action, result)
	default:
		return fmt.Errorf("unknown Slack preview interaction %q", action.Kind)
	}
	if err != nil {
		return err
	}
	state.Runtime = session
	state.Messages = projectSlackMessages(channel.Fields["messages"].Coll.GetList())
	state.Modal = projectSlackView(slackTopModal(session))
	state.Home = projectSlackView(session.Fields["appHome"])
	return nil
}

func (vm *VM) slackPreviewComponentAction(session, modal, message Value, action slacklocal.Interaction, result *Result) error {
	if modal.Kind != ValueObject && action.Kind != "button" {
		return fmt.Errorf("there is no open Slack modal")
	}
	surface := modal
	if action.Kind == "button" && action.MessageID != "" {
		if message.Kind != ValueObject {
			return fmt.Errorf("Slack message for button is unavailable")
		}
		surface = message
		session.Fields["__slackMessage"] = message
		defer delete(session.Fields, "__slackMessage")
	} else if surface.Kind != ValueObject {
		surface = session.Fields["appHome"]
	}
	if surface.Kind != ValueObject {
		return fmt.Errorf("there is no open Slack view")
	}
	if len(action.Values) > 0 {
		controls := make(map[string]Value)
		slackPreviewControls(surface, controls)
		for name, value := range action.Values {
			control, found := controls[name]
			if !found {
				return fmt.Errorf("Slack view has no input named %q", name)
			}
			if _, err := vm.slackCall(control, "setValue", []Value{String(value)}, result); err != nil {
				return err
			}
		}
	}
	switch action.Kind {
	case "submit", "close":
		_, err := vm.slackCall(modal, action.Kind, nil, result)
		return err
	case "button", "lookup":
		control := surface
		for _, index := range action.Component {
			children := control.Fields["components"].Coll.GetList()
			if index < 0 || index >= len(children) {
				return fmt.Errorf("Slack component index is outside the view")
			}
			control = children[index]
		}
		if action.Name != "" && control.Fields["name"].Text != action.Name {
			return fmt.Errorf("Slack component name no longer matches the view")
		}
		kind := control.Fields["kind"].Text
		if action.Kind == "button" && kind == "button" {
			_, err := vm.slackCall(control, "click", nil, result)
			return err
		}
		if action.Kind == "lookup" && kind == "externalselect" {
			_, err := vm.slackCall(control, "query", []Value{String(action.Text)}, result)
			return err
		}
		return fmt.Errorf("Slack component does not support %s", action.Kind)
	}
	return fmt.Errorf("unknown Slack view interaction %q", action.Kind)
}

func slackPreviewControls(parent Value, result map[string]Value) {
	for _, child := range parent.Fields["components"].Coll.GetList() {
		if name := child.Fields["name"].Text; name != "" && slackValueComponent(child.Fields["kind"].Text) {
			result[name] = child
		}
		slackPreviewControls(child, result)
	}
}

func (vm *VM) slackToggleReaction(session, message Value, name string, app *slacklocal.App, result *Result) error {
	if message.Kind != ValueObject {
		return fmt.Errorf("Slack message for reaction is unavailable")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("a Slack reaction name is required")
	}
	userID := session.Fields["user"].Fields["id"]
	reactions := message.Fields["reactions"]
	eventName, eventClass := "reaction_added", "Slack.ReactionAddedEvent"
	index := -1
	for i, reaction := range reactions.Coll.GetList() {
		if reaction.Fields["name"].Text == name {
			index = i
			break
		}
	}
	if index >= 0 {
		reactions.SetList(append(reactions.Coll.GetList()[:index], reactions.Coll.GetList()[index+1:]...))
		eventName, eventClass = "reaction_removed", "Slack.ReactionRemovedEvent"
	} else {
		users := typedList("List<String>")
		users.SetList(append(users.Coll.GetList(), userID))
		reaction := slackObject("Slack.Reaction", map[string]Value{"name": String(name), "count": Int(1), "users": users})
		reactions.SetList(append(reactions.Coll.GetList(), reaction))
	}
	message.Fields["reactions"] = reactions
	if _, found := app.Events[eventName]; found {
		item := slackObject(eventClass+".Item", map[string]Value{
			"channel": message.Fields["channelId"], "ts": message.Fields["ts"], "type": String("message"),
		})
		event := slackObject(eventClass, map[string]Value{"reaction": String(name), "user": userID, "item": item})
		return vm.slackDispatch(session, app, "event", eventName, "", message, event, result)
	}
	return nil
}

func projectSlackView(value Value) *slacklocal.PreviewView {
	if value.Kind != ValueObject {
		return nil
	}
	return &slacklocal.PreviewView{
		Title:       value.Fields["title"].Text,
		SubmitLabel: value.Fields["submitLabel"].Text,
		CloseLabel:  value.Fields["closeLabel"].Text,
		Components:  projectSlackComponents(value.Fields["components"].Coll.GetList()),
	}
}

func projectSlackComponents(values []Value) []slacklocal.PreviewComponent {
	components := make([]slacklocal.PreviewComponent, 0, len(values))
	for _, v := range values {
		var options []slacklocal.PreviewOption
		options = projectSlackOptions(options, v.Fields["options"].Coll.GetList(), "")
		for _, group := range v.Fields["optionGroups"].Coll.GetList() {
			options = projectSlackOptions(options, group.Fields["options"].Coll.GetList(), group.Fields["label"].Text)
		}
		components = append(components, slacklocal.PreviewComponent{
			Kind: v.Fields["kind"].Text, Name: v.Fields["name"].Text, Label: v.Fields["label"].Text,
			Text: v.Fields["text"].Text, Placeholder: v.Fields["placeholder"].Text,
			Value: slackViewText(v.Fields["value"]), Required: v.Fields["required"].Bool,
			Options: options, Components: projectSlackComponents(v.Fields["components"].Coll.GetList()),
		})
	}
	return components
}

func projectSlackOptions(out []slacklocal.PreviewOption, values []Value, group string) []slacklocal.PreviewOption {
	for _, value := range values {
		out = append(out, slacklocal.PreviewOption{
			Label: value.Fields["label"].Text, Value: slackViewText(value.Fields["identifier"]), Group: group,
		})
	}
	return out
}

func projectSlackMessages(values []Value) []slacklocal.PreviewMessage {
	messages := make([]slacklocal.PreviewMessage, 0, len(values))
	for _, v := range values {
		reactions := make(map[string]int)
		for _, reaction := range v.Fields["reactions"].Coll.GetList() {
			reactions[reaction.Fields["name"].Text] = int(reaction.Fields["count"].Int)
		}
		messages = append(messages, slacklocal.PreviewMessage{
			ID: v.Fields["ts"].Text, Text: v.Fields["text"].Text, Reactions: reactions,
			Components: projectSlackComponents(v.Fields["components"].Coll.GetList()),
		})
	}
	return messages
}
