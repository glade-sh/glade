package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/slacklocal"
)

func TestSlackViewBindingsPreserveTypesAndFormatText(t *testing.T) {
	env := map[string]Value{
		"record":    slackEncodeViewLiteral(map[string]any{"name": "Opportunity", "count": 2}),
		"closeDate": platformScalar("Date", "2222-12-31"),
	}
	for _, tc := range []struct {
		expression string
		want       Value
	}{
		{"{!record.count}", Int(2)},
		{"{!record.missing}", Null},
		{"{!record.name} ({!record.count})", String("Opportunity (2)")},
		{"Close date: {!closeDate}", String("Close date: Tue Dec 31 00:00:00 GMT 2222")},
	} {
		got, err := slackBindViewString(tc.expression, env)
		if err != nil || !got.Equal(tc.want) {
			t.Fatalf("bind %q = %v, %v; want %v", tc.expression, got, err, tc.want)
		}
	}
	if _, err := slackBindViewString("{!SUBSTITUTE(record.name, 'old', 'new')}", env); err == nil {
		t.Fatal("expected unsupported formula error")
	}
}

func TestSlackViewIterationAndOptionGroups(t *testing.T) {
	env := map[string]Value{
		"options": slackEncodeViewLiteral([]any{
			map[string]any{"label": "Available", "options": []any{map[string]any{"identifier": "one", "label": "One"}}},
		}),
		"records": slackEncodeViewLiteral([]any{map[string]any{"text": "First"}, map[string]any{"text": "Second"}}),
	}
	definitions := []slacklocal.Component{
		{
			Definition: "iteration",
			Properties: map[string]any{"foreach": "{!records}", "foritem": "record"},
			Components: []slacklocal.Component{{Definition: "section", Properties: map[string]any{
				"text": map[string]any{"type": "mrkdwn", "text": "*{!record.text}*"},
			}}},
		},
		{Definition: "select", Properties: map[string]any{"name": "items", "options": "{!options}"}},
	}
	components, err := (slackViewRenderer{}).render(definitions, env)
	if err != nil {
		t.Fatal(err)
	}
	if len(components) != 3 || components[0].Fields["text"].Text != "*First*" || components[1].Fields["text"].Text != "*Second*" {
		t.Fatalf("iteration produced %v", components)
	}
	selectInput := components[2]
	if options := selectInput.Fields["options"]; len(options.Coll.GetList()) != 0 {
		t.Fatalf("expected separate option groups, got %v", options)
	}
	groups := selectInput.Fields["optionGroups"].Coll.GetList()
	if len(groups) != 1 || groups[0].Fields["label"].Text != "Available" {
		t.Fatalf("option groups = %v", groups)
	}
	options := groups[0].Fields["options"].Coll.GetList()
	if len(options) != 1 || options[0].Fields["identifier"].Text != "one" || options[0].Fields["label"].Text != "One" {
		t.Fatalf("group options = %v", options)
	}
}

func TestSlackModalKeepsInputsWhenPushingAndClosing(t *testing.T) {
	input := Object("Slack.TestHarness.TextInput")
	input.Fields["kind"] = String("textinput")
	input.Fields["name"] = String("Name")
	block := Object("Slack.TestHarness.Input")
	block.Fields["kind"] = String("input")
	block.Fields["name"] = String("name_block")
	block.Fields["required"] = Bool(true)
	block.Fields["components"] = List(input)
	modal := Object("Slack.TestHarness.Modal")
	modal.Fields["kind"] = String("modal")
	modal.Fields["components"] = List(block)

	errors := slackRequiredInputErrors(modal)
	if _, ok := slackViewMapLookup(errors, "name_block"); !ok {
		t.Fatalf("missing required input error: %v", errors)
	}
	machine := &VM{}
	if _, _, _, _, err := machine.callSlackComponents(input, "setValue", []Value{String("Paris")}, &Result{}); err != nil {
		t.Fatal(err)
	}
	if errors := slackRequiredInputErrors(modal); len(errors.Coll.GetMap()) != 0 {
		t.Fatalf("unexpected required input error: %v", errors)
	}

	nested := Object("Slack.TestHarness.Modal")
	session := Object("Slack.TestHarness.UserSession")
	session.Fields["modalStack"] = List(modal, nested)
	slackPopModal(session, nested)
	top := slackTopModal(session)
	form := slackViewMap()
	slackCollectModalValues(top, &form, map[string]Value{})
	if got, ok := slackViewMapLookup(form, "Name"); !ok || got.Text != "Paris" {
		t.Fatalf("value after closing pushed modal = %v, present = %v", got, ok)
	}
}
