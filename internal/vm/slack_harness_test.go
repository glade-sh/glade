package vm

import "testing"

func TestSlackBotMessageMutationsRespectClientTeam(t *testing.T) {
	machine := New(nil)
	state := newSlackState()
	firstTeam := state.Fields["defaultTeam"]
	secondTeam := newSlackTeam(state, "other")
	secondChannel := newSlackChannel(state, secondTeam, "general", false)
	secondUser := newSlackUser(state, secondTeam, "other@example.invalid", "Other User")
	machine.slackActiveSession = newSlackSession(state, secondUser, secondChannel)
	app := slackObject("Slack.App", map[string]Value{"name": String("Example")})
	result := &Result{}

	botForTeam := func(team Value) Value {
		t.Helper()
		client, handled, err := machine.slackSDKMember(app, "getbotclientforteam", []Value{team.Fields["id"]}, result)
		if !handled || err != nil {
			t.Fatalf("getBotClientForTeam: handled=%t, error=%v", handled, err)
		}
		return client
	}
	call := func(client Value, method, requestType string, fields map[string]Value, wantError string) Value {
		t.Helper()
		response, handled, err := machine.slackClientMember(client, method, []Value{slackObject(requestType, fields)}, result)
		if !handled || err != nil || response.Fields["ok"].Bool != (wantError == "") || response.Fields["error"].Text != wantError {
			t.Fatalf("%s: handled=%t, error=%v, response ok=%t error=%q, want error=%q", method, handled, err, response.Fields["ok"].Bool, response.Fields["error"].Text, wantError)
		}
		return response
	}

	firstBot, secondBot := botForTeam(firstTeam), botForTeam(secondTeam)
	channelID := secondChannel.Fields["id"]
	posted := call(secondBot, "chatpostmessage", "Slack.ChatPostMessageRequest", map[string]Value{
		"channel": channelID, "text": String("original"),
	}, "")
	timestamp := posted.Fields["ts"]
	update := map[string]Value{"channel": channelID, "ts": timestamp, "text": String("edited")}
	remove := map[string]Value{"channel": channelID, "ts": timestamp}

	call(firstBot, "chatupdate", "Slack.ChatUpdateRequest", update, "channel_not_found")
	call(firstBot, "chatdelete", "Slack.ChatDeleteRequest", remove, "channel_not_found")
	if got := slackFindMessage(secondChannel, timestamp.Text).Fields["text"].Text; got != "original" {
		t.Fatalf("message after cross-team attempts = %q, want original", got)
	}
	call(secondBot, "chatupdate", "Slack.ChatUpdateRequest", update, "")
	if got := slackFindMessage(secondChannel, timestamp.Text).Fields["text"].Text; got != "edited" {
		t.Fatalf("message after same-team update = %q, want edited", got)
	}
	call(secondBot, "chatdelete", "Slack.ChatDeleteRequest", remove, "")
	if slackFindMessage(secondChannel, timestamp.Text).Kind != ValueNull {
		t.Fatal("same-team delete left the message in the channel")
	}
}
