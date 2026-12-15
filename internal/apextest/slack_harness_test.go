package apextest

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestRunSlackHarnessLoadsProjectDefinitions(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "force-app", "main", "default")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(base, "slackapps/WorkspaceApp.slackapp"), `commands:
  /echo:
    action:
      definition: apex__action__EchoDispatcher
  /post:
    action:
      definition: apex__action__PostDispatcher
globalShortcuts:
  reopen:
    action:
      definition: apex__action__ReopenDispatcher
`)
	writeFile(t, filepath.Join(base, "viewdefinitions/echo.view"), `schema:
  properties:
    body:
      type: string
components:
  - definition: modal
    properties:
      title: Preview
    components:
      - definition: section
        properties:
          text: "{!view.properties.body}"
`)
	writeFile(t, filepath.Join(base, "classes/EchoDispatcher.cls"), `public class EchoDispatcher extends Slack.SlashCommandDispatcher {
    public static Integer dispatches = 0;
    public static Integer callbacks = 0;
    public override Slack.ActionHandler invoke(Slack.SlashCommandParameters parameters, Slack.RequestContext context) {
        dispatches++;
        System.assertEquals('/echo', parameters.getCommand());
        return Slack.ActionHandler.modal(new Body(parameters.getText()));
    }
    public class Body implements Slack.ModalHandler {
        private String text;
        public Body(String text) { this.text = text; }
        public Slack.ModalView call() {
            EchoDispatcher.callbacks++;
            Slack.ViewReference view = Slack.View.echo.get();
            view.setParameter('body', text);
            return new Slack.ModalView.builder().viewReference(view).build();
        }
    }
}`)
	writeFile(t, filepath.Join(base, "classes/ReopenDispatcher.cls"), `public class ReopenDispatcher extends Slack.ShortcutDispatcher {
    public override Slack.ActionHandler invoke(Slack.ShortcutParameters parameters, Slack.RequestContext context) {
        return Slack.ActionHandler.modal(new EchoDispatcher.Body(parameters.getCallbackId()));
    }
}`)
	writeFile(t, filepath.Join(base, "classes/PostDispatcher.cls"), `public class PostDispatcher extends Slack.SlashCommandDispatcher {
    public static Slack.ChatPostMessageResponse response;

    public override Slack.ActionHandler invoke(Slack.SlashCommandParameters parameters, Slack.RequestContext context) {
        return Slack.ActionHandler.ack(new Post(parameters.getText(), context));
    }

    public class Post implements Slack.RunnableHandler {
        private String text;
        private Slack.RequestContext context;
        public Post(String text, Slack.RequestContext context) { this.text = text; this.context = context; }
        public void run() {
            if (text == 'Reject in Apex') {
                throw new PostException(text);
            }
            Slack.BotClient bot = context.getApp().getBotClientForTeam(context.getTeamId());
            PostDispatcher.response = bot.chatPostMessage(Slack.ChatPostMessageRequest.builder()
                .channel(context.getChannelId()).text(text).build());
        }
    }

    public class PostException extends Exception {}
}`)
	writeFile(t, filepath.Join(base, "classes/WorkspaceAppTest.cls"), `@IsTest
private class WorkspaceAppTest {
    static Slack.App app = Slack.App.WorkspaceApp.get();
    static Slack.TestHarness.State workspace = new Slack.TestHarness().getNewSlackState();

    @IsTest static void commandsAndShortcutsUseProjectViews() {
        Slack.TestHarness.UserSession session = workspace.createUserSession();
        session.executeSlashCommand('/echo', 'Offline check', app);
        System.assertEquals(1, EchoDispatcher.dispatches);
        System.assertEquals(1, EchoDispatcher.callbacks);
        Slack.TestHarness.Modal modal = session.getTopModal();
        System.assertEquals('Preview', modal.getTitle());
        System.assertEquals('Slack.TestHarness.Section', String.valueOf(Slack.TestHarness.Section.class));
        Slack.TestHarness.Section section = (Slack.TestHarness.Section) modal.getComponent(0, Slack.TestHarness.Section.class);
        System.assertEquals('Offline check', section.getText());

        session.executeGlobalShortcut('reopen', app);
        Slack.TestHarness.Modal shortcutModal = session.getTopModal();
        section = (Slack.TestHarness.Section) shortcutModal.getComponent(0, Slack.TestHarness.Section.class);
        System.assertEquals('reopen', section.getText());
        shortcutModal.close();
        System.assertEquals(modal, session.getTopModal());
    }

    @IsTest static void sessionsStartWithTheirOwnModals() {
        Slack.TestHarness.UserSession session = workspace.createUserSession();
        Slack.TestHarness.UserSession other = workspace.createUserSession();
        session.executeSlashCommand('/echo', 'Session one', app);
        System.assertEquals(null, other.getTopModal());
    }

    @IsTest static void unregisteredCommandDoesNotDispatch() {
        Slack.TestHarness.UserSession session = workspace.createUserSession();
        session.executeSlashCommand('/echo', 'Registered control', app);
        System.assertEquals(1, EchoDispatcher.dispatches);
        System.assertEquals(1, EchoDispatcher.callbacks);
        session.executeSlashCommand('/missing', 'Unregistered command', app);
    }

    private class RejectPost extends Slack.BotClientMock {
        private String channelId;
        public RejectPost(String channelId) { super(); this.channelId = channelId; }
        public override Slack.ChatPostMessageResponse chatPostMessage(Slack.ChatPostMessageRequest request) {
            System.assertEquals(channelId, request.getChannel());
            System.assertEquals('Blocked by mock', request.getText());
            Slack.ChatPostMessageResponse response = new Slack.ChatPostMessageResponse();
            response.setOk(false);
            response.setError('mock_rejected');
            return response;
        }
    }

    @IsTest static void botMockReceivesRequestAndCanBeCleared() {
        Slack.TestHarness.UserSession session = workspace.createUserSession();
        RejectPost mock = new RejectPost(session.getOpenChannel().getId());
        workspace.setBotClientMock(mock);
        session.executeSlashCommand('/post', 'Blocked by mock', app);
        System.assertEquals(false, PostDispatcher.response.isOk());
        System.assertEquals('mock_rejected', PostDispatcher.response.getError());
        System.assertEquals(0, session.getMessageCount());

        workspace.clearBotClientMock();
        session.executeSlashCommand('/post', 'After clearing bot mock', app);
        System.assertEquals(true, PostDispatcher.response.isOk());
        System.assertEquals(1, session.getMessageCount());

        workspace.setBotClientMock(mock);
        workspace.clearAllClientMocks();
        session.executeSlashCommand('/post', 'After clearing all mocks', app);
        System.assertEquals(true, PostDispatcher.response.isOk());
        System.assertEquals(2, session.getMessageCount());
        workspace.setBotClientMock(mock);
    }

    @IsTest static void throwingCallbackSurfacesItsApexException() {
        Slack.TestHarness.UserSession session = workspace.createUserSession();
        Boolean caught = false;
        try {
            session.executeSlashCommand('/post', 'Reject in Apex', app);
        } catch (PostDispatcher.PostException failure) {
            System.assertEquals('Reject in Apex', failure.getMessage());
            caught = true;
        }
        System.assert(caught, 'Expected the project callback to throw');
        System.assertEquals(0, session.getMessageCount());
    }

    @IsTest static void freshTestUsesDefaultBotAndChannel() {
        Slack.TestHarness.UserSession session = workspace.createUserSession();
        System.assertEquals(null, PostDispatcher.response);
        System.assertEquals(0, session.getMessageCount());
        System.assertEquals(null, session.getTopModal());
        session.executeSlashCommand('/post', 'Fresh session', app);
        System.assertEquals(true, PostDispatcher.response.isOk());
        System.assertEquals(1, session.getMessageCount());
        System.assertEquals('Fresh session', session.getMessages()[0].getText());
    }
}`)
	run := Run(loadTestIndex(t, root), Options{})
	if got := run.Summary(); got.Total != 6 || got.Passed != 5 || got.Failed != 1 || len(run.Suites) != 1 {
		data, _ := json.Marshal(run)
		t.Fatalf("expected five Slack harness passes and one unregistered command failure: %s", data)
	}
	for _, result := range run.Suites[0].Cases {
		if result.MethodName != "unregisteredCommandDoesNotDispatch" {
			continue
		}
		const want = `Slack command "/missing" is not registered in app WorkspaceApp`
		if result.Status != testreport.StatusFail || result.Problem == nil || result.Problem.Message != want {
			t.Fatalf("unregistered command status = %s, problem = %+v; want %q", result.Status, result.Problem, want)
		}
		return
	}
	t.Fatal("unregistered command case was not run")
}

func TestRunSlackHarnessKeepsExplicitAppHomeSessionsSeparate(t *testing.T) {
	for major := 54; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			base := filepath.Join(root, "force-app", "main", "default")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeFile(t, filepath.Join(base, "slackapps/SessionApp.slackapp"), `events:
  app_home_opened:
    action:
      definition: apex__action__SessionHomeDispatcher
`)
			writeFile(t, filepath.Join(base, "viewdefinitions/session_home.view"), `schema:
  properties:
    body:
      type: string
components:
  - definition: home
    components:
      - definition: section
        properties:
          text: "{!view.properties.body}"
`)
			classMetadata := `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion></ApexClass>`
			writeFile(t, filepath.Join(base, "classes/SessionHomeDispatcher.cls-meta.xml"), classMetadata)
			writeFile(t, filepath.Join(base, "classes/SessionAppTest.cls-meta.xml"), classMetadata)
			writeFile(t, filepath.Join(base, "classes/SessionHomeDispatcher.cls"), `public class SessionHomeDispatcher extends Slack.EventDispatcher {
    public override Slack.ActionHandler invoke(Slack.EventParameters parameters, Slack.RequestContext context) {
        Slack.AppHomeOpenedEvent homeEvent = (Slack.AppHomeOpenedEvent) parameters.getEvent();
        return Slack.ActionHandler.ack(new PublishHome(homeEvent, context));
    }

    public class PublishHome implements Slack.RunnableHandler {
        private Slack.AppHomeOpenedEvent homeEvent;
        private Slack.RequestContext context;

        public PublishHome(Slack.AppHomeOpenedEvent homeEvent, Slack.RequestContext context) {
            this.homeEvent = homeEvent;
            this.context = context;
        }

        public void run() {
            String userId = homeEvent.getUser();
            String teamId = context.getTeamId();
            Slack.ViewReference view = Slack.View.session_home.get();
            view.setParameter('body', userId + ':' + homeEvent.getChannel() + ':' + teamId);
            Slack.HomeView home = new Slack.HomeView.builder().viewReference(view).build();
            Slack.BotClient bot = context.getApp().getBotClientForTeam(teamId);
            Slack.ViewsPublishResponse response = bot.viewsPublish(new Slack.ViewsPublishRequest.builder()
                .userId(userId).view(home).build());
            System.assertEquals(true, response.isOk());
        }
    }
}`)
			writeFile(t, filepath.Join(base, "classes/SessionAppTest.cls"), `@IsTest
private class SessionAppTest {
    @IsTest static void explicitSessionsKeepTheirOwnAppHome() {
        Slack.App app = Slack.App.SessionApp.get();
        Slack.TestHarness.State workspace = new Slack.TestHarness().getNewSlackState();
        Slack.TestHarness.Team alphaTeam = workspace.createTeam('alpha');
        Slack.TestHarness.Team betaTeam = workspace.createTeam('beta');
        Slack.TestHarness.User alphaUser = workspace.createUser('alpha-user', 'Alpha User', alphaTeam);
        Slack.TestHarness.User betaUser = workspace.createUser('beta-user', 'Beta User', betaTeam);
        Slack.TestHarness.Channel alphaChannel = workspace.createPublicChannel(alphaTeam, 'alpha');
        Slack.TestHarness.Channel betaChannel = workspace.createPublicChannel(betaTeam, 'beta');
        Slack.TestHarness.UserSession alpha = workspace.createUserSession(alphaUser, alphaChannel);
        Slack.TestHarness.UserSession beta = workspace.createUserSession(betaUser, betaChannel);

        System.assertNotEquals(alphaTeam.getId(), betaTeam.getId());
        System.assertNotEquals(alphaUser.getId(), betaUser.getId());
        System.assertNotEquals(alphaChannel.getId(), betaChannel.getId());
        System.assertEquals(alphaUser.getId(), alpha.getUser().getId());
        System.assertEquals(betaUser.getId(), beta.getUser().getId());
        System.assertEquals(alphaTeam.getId(), alpha.getUser().getTeam().getId());
        System.assertEquals(betaTeam.getId(), beta.getUser().getTeam().getId());
        System.assertEquals(alphaChannel.getId(), alpha.getOpenChannel().getId());
        System.assertEquals(betaChannel.getId(), beta.getOpenChannel().getId());
        System.assertEquals(null, alpha.getAppHome());
        System.assertEquals(null, beta.getAppHome());

        String alphaText = alphaUser.getId() + ':' + alphaChannel.getId() + ':' + alphaTeam.getId();
        String betaText = betaUser.getId() + ':' + betaChannel.getId() + ':' + betaTeam.getId();
        System.assertEquals(alphaText, homeText(alpha.openAppHome(app)));
        System.assertEquals(null, beta.getAppHome());
        System.assertEquals(betaText, homeText(beta.openAppHome(app)));
        System.assertEquals(alphaText, homeText(alpha.getAppHome()));
        System.assertEquals(betaText, homeText(beta.getAppHome()));
    }

    private static String homeText(Slack.TestHarness.Home home) {
        Slack.TestHarness.Section section = (Slack.TestHarness.Section) home.getComponent(0, Slack.TestHarness.Section.class);
        return section.getText();
    }
}`)

			run := Run(loadTestIndex(t, root), Options{Parallelism: 1})
			if got := run.Summary(); got.Total != 1 || got.Passed != 1 {
				t.Fatalf("Slack App Home session test did not pass (%+v): %s", got, firstRunProblem(run))
			}
		})
	}
}
