package vm

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const slackHarnessPrefix = "Slack.TestHarness."
const slackBotAppField = "__slackBotApp"
const slackBotTeamField = "__slackBotTeam"

func newSlackState() Value {
	state := slackObject(slackHarnessPrefix+"State", map[string]Value{
		"channels": slackParameters(nil), "sequence": Int(0),
	})
	team := newSlackTeam(state, "local")
	channel := newSlackChannel(state, team, "general", false)
	user := newSlackUser(state, team, "local@example.invalid", "Local User")
	state.Fields["defaultTeam"] = team
	state.Fields["defaultUser"] = user
	state.Fields["defaultChannel"] = channel
	return state
}

func slackSequence(state Value, prefix string) string {
	next := state.Fields["sequence"].Int + 1
	state.Fields["sequence"] = Int(next)
	return prefix + strconv.FormatInt(next, 10)
}

func newSlackTeam(state Value, domain string) Value {
	return slackObject(slackHarnessPrefix+"Team", map[string]Value{
		"id": String(slackSequence(state, "TLOCAL")), "domain": String(domain), "name": String(domain),
	})
}

func newSlackUser(state, team Value, username, name string) Value {
	return slackObject(slackHarnessPrefix+"User", map[string]Value{
		"id": String(slackSequence(state, "ULOCAL")), "name": String(name), "username": String(username), "team": team,
	})
}

func newSlackChannel(state, team Value, name string, private bool) Value {
	id := String(slackSequence(state, "CLOCAL"))
	channel := slackObject(slackHarnessPrefix+"Channel", map[string]Value{
		"id": id, "teamId": team.Fields["id"], "name": String(name), "private": Bool(private),
		"messages": typedList("List<Slack.TestHarness.Message>"),
	})
	channels := state.Fields["channels"]
	channels.Coll.GetMap()[mapKey(id)] = channel
	channels.Coll.GetMapKeys()[mapKey(id)] = id
	return channel
}

func newSlackSession(state, user, channel Value) Value {
	return slackObject(slackHarnessPrefix+"UserSession", map[string]Value{
		"state": state, "user": user, "openChannelId": channel.Fields["id"],
		"modalStack": typedList("List<Slack.TestHarness.Modal>"),
	})
}

func slackChannel(state, id Value) Value {
	if channel, found := state.Fields["channels"].Coll.GetMap()[mapKey(id)]; found {
		return channel
	}
	return Null
}

func slackOpenChannel(session Value) Value {
	return slackChannel(session.Fields["state"], session.Fields["openChannelId"])
}

func slackPostMessage(session, channel Value, text string) Value {
	return slackStoreMessage(session, channel, slackMessageForText(text))
}

func slackStoreMessage(session, channel, message Value) Value {
	state := session.Fields["state"]
	message.Fields["ts"] = String(slackSequence(state, ""))
	message.Fields["channelId"] = channel.Fields["id"]
	message.Fields["userId"] = session.Fields["user"].Fields["id"]
	message.Fields["reactions"] = typedList("List<Slack.Reaction>")
	messages := channel.Fields["messages"]
	messages.SetList(append(messages.Coll.GetList(), message))
	channel.Fields["messages"] = messages
	return message
}

func slackFindMessage(channel Value, ts string) Value {
	for _, message := range channel.Fields["messages"].Coll.GetList() {
		if message.Fields["ts"].Text == ts {
			return message
		}
	}
	return Null
}

func (vm *VM) callSlackProjectMember(receiver Value, method string, args []Value, result *Result) (Value, Value, bool, bool, error) {
	if vm.slackCatalog == nil {
		return Null, receiver, false, false, nil
	}
	if value, updated, mutated, handled, err := vm.callSlackComponents(receiver, method, args, result); handled || err != nil {
		return value, updated, mutated, handled, err
	}
	if runtimeObjectType(receiver) == slackHarnessPrefix+"Channel" {
		switch strings.ToLower(method) {
		case "adduser", "removeuser", "canbeopenedbyuser":
			return vm.callSlackLocalHarnessMember(receiver, method, args)
		}
	}
	value, handled, err := vm.slackSDKMember(receiver, strings.ToLower(method), args, result)
	return value, receiver, false, handled, err
}

func (vm *VM) slackSDKMember(receiver Value, method string, args []Value, result *Result) (Value, bool, error) {
	var arg Value
	if len(args) != 0 {
		arg = args[0]
	}
	switch runtimeObjectType(receiver) {
	case "Slack.TestHarness":
		if method == "getnewslackstate" && len(args) == 0 {
			return newSlackState(), true, nil
		}
	case slackHarnessPrefix + "State":
		return vm.slackStateMember(receiver, method, args)
	case slackHarnessPrefix + "UserSession":
		return vm.slackSessionMember(receiver, method, args, result)
	case "Slack.App":
		switch {
		case method == "getappclient" && len(args) == 0:
			return Object("Slack.AppClient"), true, nil
		case method == "getbotclientforteam" && len(args) == 1:
			return slackObject("Slack.BotClient", map[string]Value{
				slackBotAppField: receiver.Fields["name"], slackBotTeamField: arg,
			}), true, nil
		case method == "getuserclientforteam" && len(args) == 2:
			return Object("Slack.UserClient"), true, nil
		}
	case "Slack.ViewReference":
		properties := receiver.Fields["properties"]
		switch {
		case method == "setparameter" && len(args) == 2 && arg.Kind == ValueString && properties.Kind == ValueMap:
			key := mapKey(arg)
			properties.Coll.GetMap()[key] = args[1]
			properties.Coll.GetMapKeys()[key] = arg
			return Null, true, nil
		case method == "getparameter" && len(args) == 1 && arg.Kind == ValueString:
			if value, found := properties.Coll.GetMap()[mapKey(arg)]; found {
				return value, true, nil
			}
			return Null, true, nil
		}
	case "Slack.AppClient", "Slack.BotClient", "Slack.UserClient":
		return vm.slackClientMember(receiver, method, args, result)
	case slackHarnessPrefix + "Channel":
		if method == "sendmessage" && len(args) == 2 && arg.Type == slackHarnessPrefix+"UserSession" && args[1].Kind == ValueString {
			return slackPostMessage(arg, receiver, args[1].Text), true, nil
		}
	case "Slack.OptionDataResponse":
		if len(args) == 0 && (method == "getoptions" || method == "getoptiongroups") {
			if _, value, ok := objectFieldValue(receiver, strings.TrimPrefix(method, "get")); ok {
				return value, true, nil
			}
			return Null, true, nil
		}
	case "Slack.Option":
		if method == "getlabel" {
			return receiver.Fields["text"], true, nil
		}
		if method == "getidentifier" {
			return receiver.Fields["value"], true, nil
		}
	}
	// Backed objects must return their actual fields before generated SDK
	// methods can create a passive default with the same return type.
	if len(args) == 0 && strings.HasPrefix(runtimeObjectType(receiver), "Slack.") {
		for _, prefix := range []string{"get", "is"} {
			if name, ok := strings.CutPrefix(method, prefix); ok {
				if _, value, ok := objectFieldValue(receiver, name); ok {
					return value, true, nil
				}
			}
		}
	}
	return Null, false, nil
}

func (vm *VM) slackStateMember(state Value, method string, args []Value) (Value, bool, error) {
	if state.Fields["channels"].Kind != ValueMap {
		return Null, false, nil
	}
	team := state.Fields["defaultTeam"]
	switch method {
	case "setappclientmock", "setbotclientmock", "setuserclientmock":
		if len(args) == 1 {
			state.Fields[strings.TrimPrefix(method, "set")] = args[0]
			return Null, true, nil
		}
	case "clearappclientmock", "clearbotclientmock", "clearuserclientmock":
		if len(args) == 0 {
			delete(state.Fields, strings.TrimPrefix(method, "clear"))
			return Null, true, nil
		}
	case "clearallclientmocks":
		if len(args) == 0 {
			delete(state.Fields, "appclientmock")
			delete(state.Fields, "botclientmock")
			delete(state.Fields, "userclientmock")
			return Null, true, nil
		}
	case "createteam":
		if len(args) == 1 || len(args) == 2 {
			return newSlackTeam(state, args[0].Text), true, nil
		}
	case "createuser":
		if len(args) >= 2 && len(args) <= 4 {
			if len(args) > 2 {
				team = args[2]
			}
			return newSlackUser(state, team, args[0].Text, args[1].Text), true, nil
		}
	case "createpublicchannel", "createprivatechannel":
		if len(args) >= 1 && len(args) <= 3 {
			name := args[0].Text
			if len(args) > 1 {
				team, name = args[0], args[1].Text
			}
			return newSlackChannel(state, team, name, method == "createprivatechannel"), true, nil
		}
	case "createusersession":
		user, channel := state.Fields["defaultUser"], state.Fields["defaultChannel"]
		if len(args) == 2 {
			user, channel = args[0], args[1]
		}
		if len(args) == 0 || len(args) == 2 {
			session := newSlackSession(state, user, channel)
			vm.slackViewOwner(session)
			return session, true, nil
		}
	case "getchannel":
		if len(args) == 2 {
			return slackChannel(state, args[1]), true, nil
		}
	case "getdefaultteam", "getdefaultuser", "getdefaultchannel":
		if len(args) == 0 {
			_, value, _ := objectFieldValue(state, strings.TrimPrefix(method, "get"))
			return value, true, nil
		}
	}
	return Null, false, nil
}

func (vm *VM) slackSessionMember(session Value, method string, args []Value, result *Result) (Value, bool, error) {
	channel := slackOpenChannel(session)
	if channel.Kind != ValueObject {
		return Null, false, nil
	}
	switch method {
	case "gettopmodal":
		return slackTopModal(session), true, nil
	case "getapphome":
		if home, found := session.Fields["appHome"]; found {
			return home, true, nil
		}
		return Null, true, nil
	case "getopenchannel":
		return channel, true, nil
	case "getstate", "getuser", "getmodalstack":
		_, value, _ := objectFieldValue(session, strings.TrimPrefix(method, "get"))
		return value, true, nil
	case "getmessages":
		return channel.Fields["messages"], true, nil
	case "getmessagecount":
		return Int(int64(len(channel.Fields["messages"].Coll.GetList()))), true, nil
	case "openchannel":
		if len(args) == 1 {
			channel = slackChannel(session.Fields["state"], args[0])
			if channel.Kind != ValueObject {
				return Null, true, fmt.Errorf("Slack channel %q is unavailable", args[0].Text)
			}
			session.Fields["openChannelId"] = args[0]
			return channel, true, nil
		}
	case "postmessage":
		if len(args) == 1 && args[0].Kind == ValueString {
			return slackPostMessage(session, channel, args[0].Text), true, nil
		}
	case "closemodal", "closeallmodals":
		stack := session.Fields["modalStack"]
		if method == "closeallmodals" {
			stack.SetList(nil)
		} else if len(stack.Coll.GetList()) > 0 {
			stack.SetList(stack.Coll.GetList()[:len(stack.Coll.GetList())-1])
		}
		session.Fields["modalStack"] = stack
		return Null, true, nil
	case "executeslashcommand", "executeglobalshortcut", "executemessageshortcut", "executeevent", "openapphome":
		return vm.slackHarnessDispatch(session, method, args, result)
	}
	return Null, false, nil
}

func (vm *VM) slackHarnessDispatch(session Value, method string, args []Value, result *Result) (Value, bool, error) {
	if len(args) == 0 {
		return Null, true, fmt.Errorf("Slack %s requires an app", method)
	}
	appValue := args[len(args)-1]
	app, found := vm.slackCatalog.App(appValue.Fields["name"].Text)
	if !found {
		return Null, true, fmt.Errorf("Slack %s requires a local app reference", method)
	}
	var kind, name, text string
	var message, event Value
	switch method {
	case "openapphome":
		kind = "home"
	case "executeevent":
		kind, event = "event", args[0]
		name = slackEventName(event)
	case "executeglobalshortcut":
		kind, name = "globalShortcut", args[0].Text
	case "executemessageshortcut":
		if len(args) != 3 {
			return Null, true, fmt.Errorf("Slack message shortcut requires a message")
		}
		kind, name, message = "messageShortcut", args[0].Text, args[1]
	case "executeslashcommand":
		kind, name = "command", args[0].Text
		if len(args) == 3 && args[1].Kind != ValueNull {
			input, err := vm.coerceAssignable("String", args[1])
			if err != nil {
				return Null, true, err
			}
			text = input.Text
		}
	}
	if err := vm.slackDispatch(session, app, kind, name, text, message, event, result); err != nil {
		return Null, true, err
	}
	if kind == "home" {
		if home, found := session.Fields["appHome"]; found {
			return home, true, nil
		}
	}
	return Null, true, nil
}

func (vm *VM) slackClientMember(client Value, method string, args []Value, result *Result) (Value, bool, error) {
	if len(args) != 1 || args[0].Kind != ValueObject {
		return Null, false, nil
	}
	clientType := runtimeObjectType(client)
	session := vm.slackActiveSession
	mockKey := strings.ToLower(strings.TrimPrefix(clientType, "Slack.")) + "mock"
	if mock := session.Fields["state"].Fields[mockKey]; mock.Kind == ValueObject {
		target, found, ambiguous := vm.resolveInstanceMethodForArgs(runtimeObjectType(mock), method, args)
		if ambiguous {
			return Null, true, vm.ambiguousOverloadError(method, args)
		}
		if found && methodHasModifier(target.Modifiers, "override") {
			if err := vm.ensureClassInitialized(target.ClassName); err != nil {
				return Null, true, err
			}
			value, err := vm.callMethodWithReceiver(target, mock, args, result)
			return value, true, err
		}
	}
	if clientType == "Slack.AppClient" {
		return Null, false, nil
	}
	switch method {
	case "viewspublish", "chatpostmessage", "reactionsget":
	case "chatupdate", "chatdelete":
		if clientType != "Slack.BotClient" {
			return Null, false, nil
		}
	default:
		return Null, false, nil
	}
	if session.Kind != ValueObject {
		return Null, true, fmt.Errorf("Slack %s requires an active local Slack interaction", method)
	}
	request := args[0]
	switch method {
	case "viewspublish":
		if user := request.Fields["userId"]; user.Text != session.Fields["user"].Fields["id"].Text {
			return slackClientResponse("ViewsPublish", "user_not_found"), true, nil
		}
		home, err := vm.slackRenderView(session, request.Fields["view"].Fields["viewReference"], result)
		if err != nil {
			return Null, true, err
		}
		if home.Type != "Slack.TestHarness.Home" {
			return Null, true, fmt.Errorf("Slack viewsPublish requires a Home view")
		}
		session.Fields["appHome"] = home
		return slackClientResponse("ViewsPublish", ""), true, nil
	case "chatpostmessage":
		channel := slackChannel(session.Fields["state"], request.Fields["channel"])
		if channel.Kind != ValueObject {
			return slackClientResponse("ChatPostMessage", "channel_not_found"), true, nil
		}
		message := slackMessageForText(request.Fields["text"].Text)
		view := request.Fields["viewReference"]
		if view.Kind != ValueObject {
			view = request.Fields["view"].Fields["viewReference"]
		}
		if view.Kind == ValueObject {
			var err error
			message, err = vm.slackRenderView(session, view, result)
			if err != nil {
				return Null, true, err
			}
			if message.Type != "Slack.TestHarness.Message" {
				return Null, true, fmt.Errorf("Slack chatPostMessage requires a message view")
			}
			message.Fields["text"] = request.Fields["text"]
		}
		if clientType == "Slack.BotClient" {
			message.Fields[slackBotAppField] = slackBotApp(client, session)
		}
		message = slackStoreMessage(session, channel, message)
		response := slackClientResponse("ChatPostMessage", "")
		response.Fields["channel"] = channel.Fields["id"]
		response.Fields["ts"] = message.Fields["ts"]
		return response, true, nil
	case "chatupdate", "chatdelete":
		value, err := vm.slackChangeBotMessage(client, session, method, request, result)
		return value, true, err
	case "reactionsget":
		channel := slackChannel(session.Fields["state"], request.Fields["channel"])
		if channel.Kind != ValueObject {
			return slackClientResponse("ReactionsGet", "channel_not_found"), true, nil
		}
		message := slackFindMessage(channel, request.Fields["timestamp"].Text)
		if message.Kind != ValueObject {
			return slackClientResponse("ReactionsGet", "message_not_found"), true, nil
		}
		response := slackClientResponse("ReactionsGet", "")
		response.Fields["message"] = slackObject("Slack.ReactionsGetResponse.Message", map[string]Value{
			"text": message.Fields["text"], "reactions": message.Fields["reactions"],
		})
		return response, true, nil
	}
	return Null, false, nil
}

func slackBotApp(client, session Value) Value {
	if owner := client.Fields[slackBotAppField]; owner.Kind == ValueString && owner.Text != "" {
		return owner
	}
	return session.Fields["__slackApp"].Fields["name"]
}

func (vm *VM) slackChangeBotMessage(client, session Value, method string, request Value, result *Result) (Value, error) {
	responseName, denied := "ChatUpdate", "cant_update_message"
	if method == "chatdelete" {
		responseName, denied = "ChatDelete", "cant_delete_message"
	}
	channelID, timestamp := request.Fields["channel"], request.Fields["ts"]
	if channelID.Text == "" || timestamp.Text == "" {
		return slackClientResponse(responseName, "missing_argument"), nil
	}
	channel := slackChannel(session.Fields["state"], channelID)
	teamID := client.Fields[slackBotTeamField].Text
	if channel.Kind != ValueObject || teamID == "" || channel.Fields["teamId"].Text != teamID {
		return slackClientResponse(responseName, "channel_not_found"), nil
	}
	message := slackFindMessage(channel, timestamp.Text)
	if message.Kind != ValueObject {
		return slackClientResponse(responseName, "message_not_found"), nil
	}
	owner := slackBotApp(client, session)
	if owner.Text == "" || !owner.Equal(message.Fields[slackBotAppField]) {
		return slackClientResponse(responseName, denied), nil
	}
	response := slackClientResponse(responseName, "")
	response.Fields["channel"] = channelID
	response.Fields["ts"] = timestamp
	if method == "chatdelete" {
		messages := channel.Fields["messages"]
		messages.SetList(slices.DeleteFunc(messages.Coll.GetList(), func(candidate Value) bool {
			return candidate.Fields["ts"].Text == timestamp.Text
		}))
		channel.Fields["messages"] = messages
		return response, nil
	}
	view, text := request.Fields["viewReference"], request.Fields["text"]
	if view.Kind == ValueObject {
		rendered, err := vm.slackRenderView(session, view, result)
		if err != nil {
			return Null, err
		}
		if rendered.Type != slackHarnessPrefix+"Message" {
			return Null, fmt.Errorf("Slack chatUpdate requires a message view")
		}
		message.Fields["components"] = rendered.Fields["components"]
	} else if text.Kind == ValueString {
		delete(message.Fields, "components")
	}
	if text.Kind == ValueString {
		message.Fields["text"] = text
	}
	response.Fields["text"] = message.Fields["text"]
	response.Fields["message"] = slackObject("Slack.Message", map[string]Value{
		"channel": channelID, "ts": timestamp, "text": message.Fields["text"], "user": message.Fields["userId"],
	})
	return response, nil
}

func slackClientResponse(method, errorCode string) Value {
	errorValue := Null
	if errorCode != "" {
		errorValue = String(errorCode)
	}
	return slackObject("Slack."+method+"Response", map[string]Value{
		"ok": Bool(errorCode == ""), "error": errorValue,
	})
}
