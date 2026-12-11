package typesys

import "testing"

func TestSlackTestHarnessPlatformSymbols(t *testing.T) {
	symbols := StandardPlatformSymbols()
	for _, want := range []struct {
		class      string
		method     string
		returnType string
		parameters []string
	}{
		{"Actions", "getComponentByName", "Object", []string{"String", "Type"}},
		{"DatePicker", "setValue", "void", []string{"String"}},
		{"ExternalSelect", "query", "void", []string{"String"}},
		{"Header", "getText", "String", nil},
		{"Section", "getComponent", "Object", []string{"Integer", "Type"}},
		{"Section", "getText", "String", nil},
		{"SelectInput", "getOptions", "List<Slack.TestHarness.Option>", nil},
		{"TextInput", "setValue", "void", []string{"String"}},
		{"Message", "getChannel", "Slack.TestHarness.Channel", nil},
		{"Option", "getValue", "Boolean", nil},
		{"OptionGroup", "getOptions", "List<Slack.TestHarness.Option>", nil},
		{"Modal", "getButtonByLabel", "Slack.TestHarness.Button", []string{"String"}},
		{"Modal", "submit", "Boolean", nil},
		{"UserSession", "getTopModal", "Slack.TestHarness.Modal", nil},
		{"UserSession", "executeSlashCommand", "void", []string{"String", "String", "Slack.App"}},
	} {
		symbol := requireStandardSymbol(t, symbols, "Slack.TestHarness."+want.class)
		requireStandardMethodReturn(t, symbol, want.method, want.parameters, want.returnType, false)
	}
	section := requireStandardSymbol(t, symbols, "Slack.TestHarness.Section")
	requireNoStandardMethod(t, section, "getId", nil, false)
	apiSection := requireStandardSymbol(t, symbols, "Slack.Section")
	requireStandardMethodReturn(t, apiSection, "getId", nil, "String", false)
}
