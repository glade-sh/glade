package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/slacklocal"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestLocalSlackPreviewDispatchAndSessionIsolation(t *testing.T) {
	root := t.TempDir()
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/slackapps/Example.slackapp"), `description: Local example
commands:
  /example:
    action:
      definition: apex__action__ExampleCommand
    title: Example command
  /publish:
    action:
      definition: apex__action__ExamplePublish
  /edit:
    action:
      definition: apex__action__ExampleMessageChange
  /edit-text:
    action:
      definition: apex__action__ExampleMessageChange
  /remove:
    action:
      definition: apex__action__ExampleMessageChange
  /deny-remove:
    action:
      definition: apex__action__ExampleMessageChange
  /fail:
    action:
      definition: apex__action__ExampleFail
globalShortcuts:
  example-global:
    action:
      definition: apex__action__ExampleShortcut
messageShortcuts:
  example-message:
    action:
      definition: apex__action__ExampleShortcut
events:
  app_home_opened:
    action:
      definition: apex__action__ExampleHome
`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/viewdefinitions/example.view"), `schema:
  properties:
    message:
      type: string
components:
  - definition: modal
    properties:
      title: Example
    components:
      - definition: section
        properties:
          text: "{!view.properties.message}"
      - definition: actions
        components:
          - definition: button
            properties:
              name: open_form
              label: Enter name
            events:
              onclick:
                definition: apex__action__ExampleForm
`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/viewdefinitions/example_form.view"), `components:
  - definition: modal
    properties:
      title: New Account
      submitLabel: Save
    events:
      onsubmit:
        definition: apex__action__ExampleForm
    components:
      - definition: input
        properties:
          label: Name
          required: true
        components:
          - definition: textInput
            properties:
              name: Name
`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/viewdefinitions/example_home.view"), `components:
  - definition: home
    components:
      - definition: header
        properties:
          text: Local home
`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/viewdefinitions/example_message.view"), `components:
  - definition: message
    components:
      - definition: actions
        components:
          - definition: button
            properties:
              name: from_message
              label: Open form
            events:
              onclick:
                definition: apex__action__ExampleForm
`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/viewdefinitions/example_edited.view"), `components:
  - definition: message
    components:
      - definition: context
        name: update_details
        components:
          - definition: text
            properties:
              text:
                type: plain_text
                text: Updated locally
`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes/ExampleCommand.cls"), `public class ExampleCommand extends Slack.SlashCommandDispatcher {
    public override Slack.ActionHandler invoke(Slack.SlashCommandParameters parameters, Slack.RequestContext context) {
        return Slack.ActionHandler.modal(new Handler(parameters.getText()), 'Example');
    }
    public class Handler implements Slack.ModalHandler {
        private String text;
        public Handler(String text) { this.text = text; }
        public Slack.ModalView call() {
            Slack.ViewReference view = Slack.View.example.get();
            view.setParameter('message', text);
            return new Slack.ModalView.builder().viewReference(view).build();
        }
    }
}`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes/ExampleShortcut.cls"), `public class ExampleShortcut extends Slack.ShortcutDispatcher {
    public override Slack.ActionHandler invoke(Slack.ShortcutParameters parameters, Slack.RequestContext context) {
        return Slack.ActionHandler.modal(new ExampleCommand.Handler('Opened from a shortcut'), 'Example');
    }
}`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes/ExampleForm.cls"), `public class ExampleForm extends Slack.ActionDispatcher {
    public override Slack.ActionHandler invoke(Map<String,Object> parameters, Slack.RequestContext context) {
        return Slack.ActionHandler.updateModal(new Handler(context));
    }
    public class Handler implements Slack.ModalHandler {
        private Slack.RequestContext context;
        public Handler(Slack.RequestContext context) { this.context = context; }
        public Slack.ModalView call() {
            Map<String,Object> fields = context.getFormData();
            if (fields.containsKey('Name')) {
                insert new Account(Name=(String) fields.get('Name'));
                System.enqueueJob(new FollowUp());
            }
            Slack.ViewReference view = Slack.View.example_form.get();
            return new Slack.ModalView.builder().viewReference(view).build();
        }
    }
    public class FollowUp implements Queueable {
        public void execute(QueueableContext context) {
            insert new Account(Name='Queued from the Slack preview');
        }
    }
}`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes/ExamplePublish.cls"), `public class ExamplePublish extends Slack.SlashCommandDispatcher {
    public override Slack.ActionHandler invoke(Slack.SlashCommandParameters parameters, Slack.RequestContext context) {
        return Slack.ActionHandler.ack(new Handler(context));
    }
    public class Handler implements Slack.RunnableHandler {
        private Slack.RequestContext context;
        public Handler(Slack.RequestContext context) { this.context = context; }
        public void run() {
            Slack.BotClient bot = context.getApp().getBotClientForTeam(context.getTeamId());
            bot.chatPostMessage(new Slack.ChatPostMessageRequest.builder().channel(context.getChannelId())
                .text('A message with a button').viewReference(Slack.View.example_message.get()).build());
        }
    }
}`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes/ExampleMessageChange.cls"), `public class ExampleMessageChange extends Slack.SlashCommandDispatcher {
    public override Slack.ActionHandler invoke(Slack.SlashCommandParameters parameters, Slack.RequestContext context) {
        return Slack.ActionHandler.ack(new Handler(parameters, context));
    }
    public class Handler implements Slack.RunnableHandler {
        private Slack.SlashCommandParameters parameters;
        private Slack.RequestContext context;
        public Handler(Slack.SlashCommandParameters parameters, Slack.RequestContext context) {
            this.parameters = parameters;
            this.context = context;
        }
        public void run() {
            Slack.BotClient bot = context.getApp().getBotClientForTeam(context.getTeamId());
            String channel = context.getChannelId();
            String ts = parameters.getText();
            String command = parameters.getCommand();
            if (command == '/edit' || command == '/edit-text') {
                Slack.ChatUpdateRequest.Builder request = new Slack.ChatUpdateRequest.Builder().channel(channel).ts(ts);
                String text = 'A message with a button';
                if (command == '/edit') {
                    request.viewReference(Slack.View.example_edited.get());
                } else {
                    text = 'Plain update';
                    request.text(text);
                }
                Slack.ChatUpdateResponse response = bot.chatUpdate(request.build());
                System.assertEquals(true, response.isOk());
                System.assertEquals(ts, response.getTs());
                System.assertEquals(channel, response.getChannel());
                System.assertEquals(text, response.getText());
                System.assertEquals(text, response.getMessage().getText());
            } else {
                Slack.ChatDeleteResponse response = bot.chatDelete(new Slack.ChatDeleteRequest.Builder().channel(channel).ts(ts).build());
                if (command == '/deny-remove') {
                    System.assertEquals(false, response.isOk());
                    System.assertEquals('cant_delete_message', response.getError());
                    return;
                }
                System.assertEquals(true, response.isOk());
                System.assertEquals(ts, response.getTs());
                System.assertEquals(channel, response.getChannel());
                System.assertEquals('message_not_found', bot.chatDelete(new Slack.ChatDeleteRequest.Builder().channel(channel).ts(ts).build()).getError());
            }
        }
    }
}`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes/ExampleFail.cls"), `public class ExampleFail extends Slack.SlashCommandDispatcher {
    public override Slack.ActionHandler invoke(Slack.SlashCommandParameters parameters, Slack.RequestContext context) {
        return Slack.ActionHandler.ack(new Handler(parameters.getText(), context));
    }
    public class Handler implements Slack.RunnableHandler {
        private String text;
        private Slack.RequestContext context;
        public Handler(String text, Slack.RequestContext context) {
            this.text = text;
            this.context = context;
        }
        public void run() {
            insert new Account(Name='Rolled back Slack record');
            Slack.BotClient bot = context.getApp().getBotClientForTeam(context.getTeamId());
            bot.chatPostMessage(new Slack.ChatPostMessageRequest.builder().channel(context.getChannelId()).text(text).build());
            System.enqueueJob(new FollowUp());
            throw new PreviewException(text);
        }
    }
    public class FollowUp implements Queueable {
        public void execute(QueueableContext context) {
            insert new Account(Name='Rolled back Slack follow-up');
        }
    }
    public class PreviewException extends Exception {}
}`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes/ExampleHome.cls"), `public class ExampleHome extends Slack.EventDispatcher {
    public override Slack.ActionHandler invoke(Slack.EventParameters parameters, Slack.RequestContext context) {
        return Slack.ActionHandler.ack(new Handler(parameters, context));
    }
    public class Handler implements Slack.RunnableHandler {
        private Slack.EventParameters parameters;
        private Slack.RequestContext context;
        public Handler(Slack.EventParameters parameters, Slack.RequestContext context) {
            this.parameters = parameters;
            this.context = context;
        }
        public void run() {
            Slack.AppHomeOpenedEvent homeEvent = (Slack.AppHomeOpenedEvent) parameters.getEvent();
            Slack.BotClient bot = Slack.App.Example.get().getBotClientForTeam(context.getTeamId());
            Slack.HomeView view = new Slack.HomeView.builder().viewReference(Slack.View.example_home.get()).build();
            bot.viewsPublish(new Slack.ViewsPublishRequest.builder().userId(homeEvent.getUser()).view(view).build());
        }
    }
}`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	org := testOrg()
	handler := New(&org)
	handler.SetProjectIndex(typesys.Build(p, schema.Schema{}))
	sendRequest := func(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://localhost:1789"+path, strings.NewReader(body))
		r.RemoteAddr = "127.0.0.1:20555"
		if method == http.MethodPost {
			r.Header.Set("Content-Type", "application/json")
		}
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	request := func(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		w := sendRequest(method, path, body, cookie)
		if w.Code != http.StatusOK {
			t.Fatalf("%s %s = %d: %s", method, path, w.Code, w.Body.String())
		}
		return w
	}
	page := request(http.MethodGet, "/slack", "", nil)
	if !strings.Contains(page.Body.String(), "Slack preview") || !strings.Contains(page.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Fatalf("missing preview document or CSP: %s", page.Result().Status)
	}
	base := "/services/data/v67.0/glade/slack"
	catalog := request(http.MethodGet, base, "", nil)
	if !strings.Contains(catalog.Body.String(), `"name":"Example"`) || !strings.Contains(catalog.Body.String(), `"name":"/example"`) {
		t.Fatalf("missing app and command: %s", catalog.Body.String())
	}
	interaction := request(http.MethodPost, base+"/Example", `{"kind":"command","name":"/example","text":"Run from the preview"}`, nil)
	var body slacklocal.Session
	if err := json.Unmarshal(interaction.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Modal == nil || body.Modal.Title != "Example" || len(body.Modal.Components) != 2 || body.Modal.Components[0].Text != "Run from the preview" {
		t.Fatalf("command modal = %+v", body.Modal)
	}
	cookies := interaction.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatal("expected an isolated preview session cookie")
	}
	if separate := request(http.MethodGet, base+"/Example", "", nil); strings.Contains(separate.Body.String(), `"modal"`) {
		t.Fatal("another browser inherited preview modal state")
	}
	if own := request(http.MethodGet, base+"/Example", "", cookies[0]); !strings.Contains(own.Body.String(), `"modal"`) {
		t.Fatal("preview modal did not survive refresh within the session")
	}
	interact := func(interaction slacklocal.Interaction) slacklocal.Session {
		t.Helper()
		raw, err := json.Marshal(interaction)
		if err != nil {
			t.Fatal(err)
		}
		result := request(http.MethodPost, base+"/Example", string(raw), cookies[0])
		var state slacklocal.Session
		if err := json.Unmarshal(result.Body.Bytes(), &state); err != nil {
			t.Fatal(err)
		}
		return state
	}
	button := interact(slacklocal.Interaction{Kind: "button", Name: "open_form", Component: []int{1, 0}})
	if button.Modal == nil || button.Modal.Title != "New Account" || button.Modal.SubmitLabel != "Save" {
		t.Fatalf("button modal = %+v", button.Modal)
	}
	interact(slacklocal.Interaction{Kind: "submit", Values: map[string]string{"Name": "Local preview account"}})
	foundAccounts := map[string]bool{}
	for _, record := range org.Objects["Account"].Records {
		if name := record.Fields["Name"]; name.Kind == storage.ValueString {
			foundAccounts[name.String] = true
		}
	}
	if !foundAccounts["Local preview account"] || !foundAccounts["Queued from the Slack preview"] {
		t.Fatal("modal submission did not persist the synchronous and queued Apex inserts")
	}
	global := interact(slacklocal.Interaction{Kind: "globalShortcut", Name: "example-global"})
	if global.Modal == nil || global.Modal.Title != "Example" {
		t.Fatalf("global shortcut modal = %+v", global.Modal)
	}
	posted := interact(slacklocal.Interaction{Kind: "post", Text: "Message for shortcut"})
	if len(posted.Messages) != 1 || posted.Messages[0].ID == "" || posted.Messages[0].Text != "Message for shortcut" {
		t.Fatalf("posted messages = %+v", posted.Messages)
	}
	message := interact(slacklocal.Interaction{Kind: "messageShortcut", Name: "example-message", MessageID: posted.Messages[0].ID})
	if message.Modal == nil || message.Modal.Title != "Example" {
		t.Fatalf("message shortcut modal = %+v", message.Modal)
	}
	home := interact(slacklocal.Interaction{Kind: "home"})
	if home.Home == nil || len(home.Home.Components) != 1 || home.Home.Components[0].Text != "Local home" {
		t.Fatalf("app home = %+v", home.Home)
	}
	published := interact(slacklocal.Interaction{Kind: "command", Name: "/publish"})
	if len(published.Messages) != 2 || published.Messages[1].Text != "A message with a button" {
		t.Fatalf("message view = %+v", published.Messages)
	}
	clicked := interact(slacklocal.Interaction{Kind: "button", Name: "from_message",
		MessageID: published.Messages[1].ID, Component: []int{0, 0}})
	if clicked.Modal == nil || clicked.Modal.Title != "New Account" {
		t.Fatalf("message button modal = %+v", clicked.Modal)
	}
	t.Run("command failures leave the org and session unchanged", func(t *testing.T) {
		accountsBefore := len(org.Objects["Account"].Records)
		for _, test := range []struct {
			body    string
			message string
		}{
			{`{"kind":"command","name":"/missing"}`, `Slack command "/missing" is not registered in app Example`},
			{`{"kind":"command","name":"/fail","text":"Preview rollback check"}`, "Preview rollback check"},
		} {
			result := sendRequest(http.MethodPost, base+"/Example", test.body, cookies[0])
			var failures []salesforceError
			if err := json.Unmarshal(result.Body.Bytes(), &failures); err != nil {
				t.Fatal(err)
			}
			if result.Code != http.StatusBadRequest || len(failures) != 1 ||
				failures[0].ErrorCode != "MALFORMED_REQUEST" || !strings.Contains(failures[0].Message, test.message) {
				t.Fatalf("failed command %s returned %d: %s", test.body, result.Code, result.Body.String())
			}
			if got := len(org.Objects["Account"].Records); got != accountsBefore {
				t.Fatalf("failed command %s changed the Account count from %d to %d", test.body, accountsBefore, got)
			}
			reloaded := request(http.MethodGet, base+"/Example", "", cookies[0])
			var state slacklocal.Session
			if err := json.Unmarshal(reloaded.Body.Bytes(), &state); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(clicked, state) {
				t.Fatalf("failed command %s changed the preview session: %s", test.body, reloaded.Body.String())
			}
		}
	})
	t.Run("bot updates and removes its existing message", func(t *testing.T) {
		id := published.Messages[1].ID
		edited := interact(slacklocal.Interaction{Kind: "command", Name: "/edit", Text: id})
		if len(edited.Messages) != 2 || edited.Messages[1].ID != id {
			t.Fatalf("message update changed channel contents: %+v", edited.Messages)
		}
		want := []slacklocal.PreviewComponent{{Kind: "context", Name: "update_details", Components: []slacklocal.PreviewComponent{
			{Kind: "text", Text: "Updated locally"},
		}}}
		if !reflect.DeepEqual(edited.Messages[1].Components, want) {
			t.Fatalf("message update components = %+v", edited.Messages[1].Components)
		}
		plain := interact(slacklocal.Interaction{Kind: "command", Name: "/edit-text", Text: id})
		if len(plain.Messages) != 2 || plain.Messages[1].ID != id || plain.Messages[1].Text != "Plain update" || len(plain.Messages[1].Components) != 0 {
			t.Fatalf("plain text edit = %+v", plain.Messages)
		}
		denied := interact(slacklocal.Interaction{Kind: "command", Name: "/deny-remove", Text: posted.Messages[0].ID})
		if !reflect.DeepEqual(denied.Messages, plain.Messages) {
			t.Fatalf("denied message removal changed the channel: %+v", denied.Messages)
		}
		removed := interact(slacklocal.Interaction{Kind: "command", Name: "/remove", Text: id})
		if len(removed.Messages) != 1 || removed.Messages[0].ID != posted.Messages[0].ID {
			t.Fatalf("message removal changed other messages: %+v", removed.Messages)
		}
	})
	for _, path := range []string{"/slack", base + "/Example"} {
		r := httptest.NewRequest(http.MethodGet, "http://localhost:1789"+path, nil)
		r.RemoteAddr = "192.0.2.1:20555"
		r.AddCookie(cookies[0])
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		cookieCount := len(w.Result().Cookies())
		if w.Code != http.StatusForbidden || cookieCount != 0 {
			t.Fatalf("non-loopback preview %s returned status %d and %d cookies", path, w.Code, cookieCount)
		}
	}
}
