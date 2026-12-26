package vm

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/slacklocal"
)

// SetSlackCatalog binds Slack source metadata from the same project generation
// as the Apex registered in this machine. Session state is always VM-local.
func (vm *VM) SetSlackCatalog(catalog *slacklocal.Catalog) {
	vm.slackCatalog = catalog
}

func slackObject(typeName string, fields map[string]Value) Value {
	object := Object(typeName)
	for name, value := range fields {
		object.Fields[name] = value
	}
	return object
}

func slackParameters(fields map[string]Value) Value {
	value := typedMap("Map<String,Object>")
	for name, entry := range fields {
		key := String(name)
		encoded := mapKey(key)
		value.Coll.GetMap()[encoded] = entry
		value.Coll.GetMapKeys()[encoded] = key
	}
	return value
}

func slackAppValue(app *slacklocal.App) Value {
	return slackObject("Slack.App", map[string]Value{
		"name":   String(app.QualifiedName()),
		"appKey": String(app.ID),
	})
}

func slackReference(name string) Value {
	return slackObject("Slack.ViewReference", map[string]Value{
		"name": String(name), "viewName": String(name),
		"properties": slackParameters(nil),
	})
}

func (vm *VM) callSlackStatic(callee string, args []Value) (Value, bool, error) {
	if vm.slackCatalog == nil || !hasTypePrefixFold(callee, "Slack") {
		return Null, false, nil
	}
	names := strings.Split(callee, ".")
	method := strings.ToLower(names[len(names)-1])
	switch {
	case len(names) == 4 && method == "get" && len(args) == 0:
		assetName := strings.Replace(names[2], "__", ".", 1)
		switch strings.ToLower(names[1]) {
		case "app":
			if app, found := vm.slackCatalog.App(assetName); found {
				return slackAppValue(app), true, nil
			}
		case "view":
			if view, found := vm.slackCatalog.View(assetName); found {
				return slackReference(view.QualifiedName()), true, nil
			}
		}
	case len(names) == 3 && strings.EqualFold(names[1], "ActionHandler"):
		switch method {
		case "ack", "clearmodal", "modal", "pushmodal", "updatemodal":
			if len(args) < 1 || len(args) > 2 || (len(args) == 2 && args[1].Kind != ValueString) {
				return Null, true, fmt.Errorf("%s expects a handler and optionally a modal title", callee)
			}
			return slackObject("Slack.ActionHandler", map[string]Value{"mode": String(method), "handler": args[0]}), true, nil
		}
	case len(names) == 3 && len(args) == 1 && args[0].Kind == ValueString:
		if strings.EqualFold(names[1], "App") && (method == "getappbykey" || method == "getappbyname") {
			if app, found := vm.slackCatalog.App(args[0].Text); found {
				return slackAppValue(app), true, nil
			}
			return Null, true, nil
		}
		if strings.EqualFold(names[1], "ViewReference") && method == "getviewbyname" {
			if view, found := vm.slackCatalog.View(args[0].Text); found {
				return slackReference(view.QualifiedName()), true, nil
			}
			return Null, true, nil
		}
	}
	return Null, false, nil
}

func (vm *VM) slackCall(receiver Value, name string, args []Value, result *Result) (Value, error) {
	if strings.HasPrefix(runtimeObjectType(receiver), "Slack.") {
		value, _, _, handled, err := vm.callSlackProjectMember(receiver, name, args, result)
		if handled || err != nil {
			return value, err
		}
	}
	method, found, ambiguous := vm.resolveInstanceMethodForArgs(runtimeObjectType(receiver), name, args)
	if ambiguous {
		return Null, vm.ambiguousOverloadError(name, args)
	}
	if !found || method.IsStatic {
		return Null, fmt.Errorf("Slack callback %s.%s is unavailable", receiver.Type, name)
	}
	if err := vm.ensureClassInitialized(method.ClassName); err != nil {
		return Null, err
	}
	return vm.callMethodWithReceiver(method, receiver, args, result)
}

func (vm *VM) slackViewOwner(session Value) Value {
	if session.Kind != ValueObject {
		return Null
	}
	key := session.Fields["__slackOwner"]
	if key.Kind != ValueString {
		key = String(fmt.Sprintf("session-%d", session.Ref))
		session.Fields["__slackOwner"] = key
	}
	if vm.slackSessions == nil {
		vm.slackSessions = make(map[string]Value)
	}
	vm.slackSessions[key.Text] = session
	return key
}

func (vm *VM) slackSessionForView(owner Value) Value {
	if owner.Kind == ValueString {
		if session, found := vm.slackSessions[owner.Text]; found {
			return session
		}
	}
	return Null
}

func (vm *VM) slackInvoke(session Value, action string, parameters Value, result *Result) error {
	class, found := strings.CutPrefix(action, "apex__action__")
	if !found || class == "" {
		return fmt.Errorf("Slack action %q must reference an Apex dispatcher", action)
	}
	if _, found := vm.lookupClass(class); !found {
		return fmt.Errorf("Slack dispatcher %s was not found", class)
	}
	vm.slackViewOwner(session)
	previous := vm.slackActiveSession
	vm.slackActiveSession = session
	defer func() { vm.slackActiveSession = previous }()
	context := vm.slackRequestContext(session)
	dispatcher, err := vm.constructValue(class, nil, nil, result)
	if err != nil {
		return err
	}
	body, err := vm.slackCall(dispatcher, "invoke", []Value{parameters, context}, result)
	if err != nil {
		return err
	}
	if body.Kind != ValueObject || !strings.EqualFold(runtimeObjectType(body), "Slack.ActionHandler") {
		return fmt.Errorf("Slack dispatcher %s did not return an action handler", class)
	}
	handler := body.Fields["handler"]
	switch mode := body.Fields["mode"].Text; mode {
	case "ack", "clearmodal":
		if mode == "clearmodal" {
			session.Fields["modalStack"] = typedList("List<Slack.TestHarness.Modal>")
		}
		if vm.typeAssignableTo(runtimeObjectType(handler), "Slack.RunnableHandler") {
			_, err = vm.slackCall(handler, "run", nil, result)
		} else {
			_, err = vm.slackCall(handler, "call", nil, result)
		}
		return err
	case "modal", "updatemodal", "pushmodal":
		view, err := vm.slackCall(handler, "call", nil, result)
		if err != nil {
			return err
		}
		modal, err := vm.slackRenderView(session, view.Fields["viewReference"], result)
		if err != nil {
			return err
		}
		if modal.Type != "Slack.TestHarness.Modal" {
			return fmt.Errorf("Slack modal handler %s did not return a modal view", class)
		}
		stack := session.Fields["modalStack"]
		if mode == "updatemodal" && len(stack.Coll.GetList()) > 0 {
			stack.Coll.GetList()[len(stack.Coll.GetList())-1] = modal
		} else {
			stack.SetList(append(stack.Coll.GetList(), modal))
		}
		session.Fields["modalStack"] = stack
		return nil
	default:
		return fmt.Errorf("Slack action handler mode %q is unsupported", mode)
	}
}

func (vm *VM) slackRequestContext(session Value) Value {
	app := session.Fields["__slackApp"]
	user := session.Fields["user"]
	channel := slackOpenChannel(session)
	formData := session.Fields["__slackFormData"]
	if formData.Kind != ValueMap {
		formData = slackParameters(nil)
	}
	fields := map[string]Value{
		"app": app, "appId": app.Fields["appKey"], "userId": user.Fields["id"],
		"channelId": channel.Fields["id"], "teamId": channel.Fields["teamId"],
		"formData": formData, "defaultOrg": Bool(true),
	}
	if message := session.Fields["__slackMessage"]; message.Kind == ValueObject {
		fields["messageContext"] = slackObject("Slack.MessageContext", map[string]Value{
			"ts": message.Fields["ts"], "text": message.Fields["text"], "userId": message.Fields["userId"],
		})
	}
	return slackObject("Slack.RequestContext", fields)
}

func slackEventName(event Value) string {
	switch runtimeObjectType(event) {
	case "Slack.AppHomeOpenedEvent":
		return "app_home_opened"
	case "Slack.ChannelRenameEvent":
		return "channel_rename"
	case "Slack.GroupRenameEvent":
		return "group_rename"
	case "Slack.ReactionAddedEvent":
		return "reaction_added"
	case "Slack.ReactionRemovedEvent":
		return "reaction_removed"
	default:
		return event.Fields["type"].Text
	}
}

func (vm *VM) slackDispatch(session Value, app *slacklocal.App, kind, name, text string, message, event Value, result *Result) error {
	var routes map[string]slacklocal.Registration
	var parameters Value
	switch kind {
	case "command":
		routes = app.Commands
		parameters = slackObject("Slack.SlashCommandParameters", map[string]Value{"command": String(name), "text": String(text)})
	case "globalShortcut", "messageShortcut":
		routes = app.GlobalShortcuts
		if kind == "messageShortcut" {
			routes = app.MessageShortcuts
			if message.Kind != ValueObject {
				return fmt.Errorf("a Slack message is required for this shortcut")
			}
		}
		parameters = slackObject("Slack.ShortcutParameters", map[string]Value{"callbackId": String(name)})
	case "home", "event":
		routes = app.Events
		if kind == "home" {
			name = "app_home_opened"
			event = slackObject("Slack.AppHomeOpenedEvent", map[string]Value{
				"type": String(name), "tab": String("home"), "user": session.Fields["user"].Fields["id"],
				"channel": slackOpenChannel(session).Fields["id"],
			})
		}
		parameters = slackObject("Slack.EventParameters", map[string]Value{"event": event})
	default:
		return fmt.Errorf("unknown Slack interaction %q", kind)
	}
	route, found := routes[name]
	if !found {
		return fmt.Errorf("Slack %s %q is not registered in app %s", kind, name, app.Name)
	}
	session.Fields["__slackApp"] = slackAppValue(app)
	session.Fields["__slackMessage"] = message
	defer delete(session.Fields, "__slackMessage")
	return vm.slackInvoke(session, route.Action.Definition, parameters, result)
}
