package slacklocal

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/inputview"
	"github.com/glade-sh/glade/internal/project"
)

func TestLoadProjectAssets(t *testing.T) {
	root := t.TempDir()
	writeAsset(t, root, "sfdx-project.json", `{"packageDirectories":[{"path":"app"}],"namespace":"local"}`)
	writeAsset(t, root, ".forceignore", "**/Hidden.slackapp\n")
	writeAsset(t, root, "app/slackapps/Hidden.slackapp", "[")
	writeAsset(t, root, "app/other/Unrelated.view", "[")
	writeAsset(t, root, "app/slackapps/Workspace.slackapp", `
commands:
  /inspect:
    action:
      definition: apex__action__local.InspectCommand
globalShortcuts:
  configure:
    action: apex__action__ConfigureShortcut
messageShortcuts:
  inspect_message:
    action: apex__action__InspectShortcut
events:
  app_home_opened:
    action: apex__action__HomeEvent
`)
	writeAsset(t, root, "app/slackapps/Workspace.slackapp-meta.xml", `<SlackApp><appKey>A000EXAMPLE</appKey></SlackApp>`)
	writeAsset(t, root, "app/slackapps/Second.slackapp", `description: Second app`)
	viewPath := "app/viewdefinitions/inspection.view"
	writeAsset(t, root, viewPath, `
schema:
  properties:
    heading:
      type: string
      defaultValue: Details
dataproviders:
  records:
    definition: apex__local.Records.lookup
    properties:
      query: "{!view.properties.heading}"
components:
  - definition: modal
    properties:
      title: "{!view.properties.heading}"
    events:
      onsubmit:
        definition: apex__action__SaveAction
        properties:
          operation: review
    components:
      - definition: section
        visibility: false
        properties:
          text:
            type: plain_text
            text: "{!records.name}"
`)
	writeAsset(t, root, viewPath+"-meta.xml", `<ViewDefinition><targetType>slack</targetType></ViewDefinition>`)
	writeAsset(t, root, "app/viewdefinitions/off_target.view", "[")
	writeAsset(t, root, "app/viewdefinitions/off_target.view-meta.xml", `<ViewDefinition><targetType>other</targetType></ViewDefinition>`)
	inputs := inputview.New()
	p, err := project.LoadWithInputs(root, inputs)
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := catalog.AppNames(), []string{"local.Second", "local.Workspace"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("app names = %v, want %v", got, want)
	}
	if got, want := catalog.ViewNames(), []string{"local.inspection"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("view names = %v, want %v", got, want)
	}
	app, ok := catalog.App("WORKSPACE")
	if !ok || app.ID != "A000EXAMPLE" || app.Commands["/inspect"].Action.ClassName() != "local.InspectCommand" ||
		app.GlobalShortcuts["configure"].Action.ClassName() != "ConfigureShortcut" ||
		app.MessageShortcuts["inspect_message"].Action.ClassName() != "InspectShortcut" ||
		app.Events["app_home_opened"].Action.ClassName() != "HomeEvent" {
		t.Fatalf("app = %#v", app)
	}
	if byID, _ := catalog.App("a000example"); byID != app {
		t.Fatal("the app ID did not resolve the same registration")
	}
	if second, ok := catalog.App("local.second"); !ok || second.ID != "local.Second" {
		t.Fatalf("local app = %#v", second)
	}
	view, ok := catalog.View("inspection")
	if !ok || view.Schema.Properties["heading"].DefaultValue != "Details" || len(view.Components) != 1 {
		t.Fatalf("view = %#v", view)
	}
	providerClass, providerMethod := view.DataProviders["records"].Target()
	if providerClass != "local.Records" || providerMethod != "lookup" {
		t.Fatalf("provider = %s.%s", providerClass, providerMethod)
	}
	modal := view.Components[0]
	if modal.Events["onsubmit"].ClassName() != "SaveAction" || modal.Events["onsubmit"].Properties["operation"] != "review" ||
		len(modal.Components) != 1 || modal.Components[0].Visibility != false {
		t.Fatalf("modal = %#v", modal)
	}
	writeAsset(t, root, viewPath, "components: []\n")
	if err := inputs.Recheck(); err == nil {
		t.Fatal("the Slack view source edit was not observed")
	}
}

func TestLoadRejectsConflictingAndMalformedAssets(t *testing.T) {
	for _, test := range []struct {
		name    string
		files   map[string]string
		message string
	}{
		{
			name: "duplicate app name",
			files: map[string]string{
				"app/first/slackapps/Demo.slackapp":  "description: Demo",
				"app/second/slackapps/Demo.slackapp": "description: Demo",
			},
			message: "duplicate Slack app Demo",
		},
		{
			name: "malformed YAML",
			files: map[string]string{
				"app/viewdefinitions/sample.view": "components: [",
			},
			message: "invalid Slack YAML",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeAsset(t, root, "sfdx-project.json", `{"packageDirectories":[{"path":"app"}]}`)
			for path, content := range test.files {
				writeAsset(t, root, path, content)
			}
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Load(p); err == nil || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("Load error = %v, want %s", err, test.message)
			}
		})
	}
}

func writeAsset(t *testing.T, root, path, contents string) {
	t.Helper()
	path = filepath.Join(root, path)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
}
