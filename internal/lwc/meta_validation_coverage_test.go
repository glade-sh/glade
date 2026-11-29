package lwc

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateTargetsMessages(t *testing.T) {
	cases := []struct {
		name    string
		targets []string
		want    []string
	}{
		{"valid", []string{"lightning__AppPage", "lightning__RecordPage"}, nil},
		{"none", nil, nil},
		{"empty", []string{""}, []string{"Lightning Component Bundle demo contains empty target", "is not a valid TARGETS"}},
		{"duplicate", []string{"lightning__Tab", "lightning__Tab"}, []string{"Lightning Component Bundle demo contains duplicate target lightning__Tab"}},
		{"unknown", []string{"lightning__Bogus"}, []string{"lightning__Bogus is not a valid TARGETS"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ComponentMeta{Targets: tc.targets, bundleName: "demo"}.validateTargets()
			if tc.want == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			var verr *MetadataValidationError
			if !errors.As(err, &verr) {
				t.Fatalf("error = %v, want MetadataValidationError", err)
			}
			if strings.Join(verr.Messages, "|") != strings.Join(tc.want, "|") {
				t.Fatalf("messages = %q, want %q", verr.Messages, tc.want)
			}
		})
	}
}

func TestValidateCapabilities(t *testing.T) {
	m := ComponentMeta{bundleName: "demo", Capabilities: []string{"lightning__dynamicComponent", "lightningCommunity__RelaxedCSP"}}
	if err := m.ValidateCapabilities(); err != nil {
		t.Fatalf("valid capabilities: %v", err)
	}
	m.Capabilities = []string{"nope"}
	if err := m.ValidateCapabilities(); err == nil || err.Error() != "nope is not a valid CAPABILITIES" {
		t.Fatalf("unknown capability error = %v", err)
	}
	m.Capabilities = []string{"lightning__dynamicComponent", "lightning__dynamicComponent"}
	if err := m.ValidateCapabilities(); err == nil || err.Error() != "Lightning Component Bundle demo contains duplicate capability lightning__dynamicComponent" {
		t.Fatalf("duplicate capability error = %v", err)
	}
}

func TestValidateCompilerConfigurationTargetConfigs(t *testing.T) {
	cases := []struct {
		name string
		meta ComponentMeta
		want string
	}{
		{"target missing", ComponentMeta{Targets: []string{"lightning__AppPage"}, TargetConfigs: []TargetConfig{{Targets: []string{"lightning__HomePage"}}}},
			`targetConfig target "lightning__HomePage" is not specified in the targets section`},
		{"tab property", ComponentMeta{Targets: []string{"lightning__Tab"}, TargetConfigs: []TargetConfig{{Targets: []string{"lightning__Tab"}, Properties: []Property{{Name: "a", Type: "String"}}}}},
			"The 'property' tag isn't supported for lightning__Tab"},
		{"tab form factors", ComponentMeta{Targets: []string{"lightning__Tab"}, TargetConfigs: []TargetConfig{{Targets: []string{"lightning__Tab"}, SupportedFormFactors: []string{"Large"}}}},
			"The 'supportedFormFactors' tag isn't supported for lightning__Tab"},
		{"action type", ComponentMeta{Targets: []string{"lightning__RecordAction"}, TargetConfigs: []TargetConfig{{Targets: []string{"lightning__RecordAction"}, ActionType: "Other"}}},
			"Invalid <actionType> tag value 'Other'. Allowed values: Action, ScreenAction."},
		{"empty form factor", ComponentMeta{Targets: []string{"lightning__AppPage"}, TargetConfigs: []TargetConfig{{Targets: []string{"lightning__AppPage"}, SupportedFormFactors: []string{""}}}},
			"You must specify a type for formfactor tag"},
		{"bad form factor", ComponentMeta{Targets: []string{"lightning__AppPage"}, TargetConfigs: []TargetConfig{{Targets: []string{"lightning__AppPage"}, SupportedFormFactors: []string{"Medium"}}}},
			"The formfactor type 'Medium' isn't valid."},
		{"record page type", ComponentMeta{Targets: []string{"lightning__RecordPage"}, TargetConfigs: []TargetConfig{{Targets: []string{"lightning__RecordPage"}, Properties: []Property{{Name: "p", Type: "Date"}}}}},
			"You specified an invalid type for 'p'"},
		{"app page duplicate", ComponentMeta{Targets: []string{"lightning__AppPage"}, TargetConfigs: []TargetConfig{{Targets: []string{"lightning__AppPage"}, Properties: []Property{{Name: "p", Type: "String"}, {Name: "p", Type: "String"}}}}},
			"More than one property has the same name: 'p'"},
		{"app page integer", ComponentMeta{Targets: []string{"lightning__AppPage"}, TargetConfigs: []TargetConfig{{Targets: []string{"lightning__AppPage"}, Properties: []Property{{Name: "p", Type: "Integer", Default: "1.5"}}}}},
			"The default value you specified '1.5' is not a valid integer."},
		{"app page boolean", ComponentMeta{Targets: []string{"lightning__AppPage"}, TargetConfigs: []TargetConfig{{Targets: []string{"lightning__AppPage"}, Properties: []Property{{Name: "p", Type: "Boolean", Default: "maybe"}}}}},
			"The default value you specified 'maybe' is invalid. It must be a Boolean."},
		{"app page type", ComponentMeta{Targets: []string{"lightning__AppPage"}, TargetConfigs: []TargetConfig{{Targets: []string{"lightning__AppPage"}, Properties: []Property{{Name: "p", Type: "Picklist"}}}}},
			"You specified an invalid type for 'p'"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.meta.ValidateCompilerConfiguration()
			if err == nil || err.Error() != tc.want {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}

	valid := ComponentMeta{Targets: []string{"lightning__AppPage", "lightning__RecordAction", "lightning__RecordPage"}, TargetConfigs: []TargetConfig{
		{Targets: []string{"lightning__AppPage"}, SupportedFormFactors: []string{"Large", "Small"}, Properties: []Property{
			{Name: "a", Type: "String"}, {Name: "b", Type: "Integer", Default: "-12"}, {Name: "c", Type: "Boolean", Default: "true"}, {Name: "d", Type: "Integer"}}},
		{Targets: []string{"lightning__RecordAction"}, ActionType: "ScreenAction"},
		{Targets: []string{"lightning__RecordPage"}, Properties: []Property{{Name: "x", Type: "Boolean"}}},
	}}
	if err := valid.ValidateCompilerConfiguration(); err != nil {
		t.Fatalf("valid configuration: %v", err)
	}
	if err := (ComponentMeta{Targets: []string{"bad"}}).ValidateCompilerConfiguration(); err == nil {
		t.Fatal("invalid target must fail before target configs")
	}
}

func TestPublicAPIIntegerDefault(t *testing.T) {
	for value, want := range map[string]bool{"": false, "+": false, "-": false, "0": true, "42": true, "-7": true, "+7": true, "1.5": false, "1e3": false, "a": false, " 1": false} {
		if got := publicAPIIntegerDefault(value); got != want {
			t.Errorf("publicAPIIntegerDefault(%q) = %v, want %v", value, got, want)
		}
	}
}

func TestSupportsTargetAndTargetConfigFor(t *testing.T) {
	m := ComponentMeta{Targets: []string{" lightning__AppPage "}, TargetConfigs: []TargetConfig{
		{Targets: []string{"lightning__HomePage"}, ActionType: "first"},
		{Targets: []string{"lightning__RecordPage"}, ActionType: "second"},
	}}
	for target, want := range map[string]bool{"": true, "lightning__apppage": true, "LIGHTNING__HOMEPAGE": true, "lightning__Tab": false} {
		if got := m.SupportsTarget(target); got != want {
			t.Errorf("SupportsTarget(%q) = %v, want %v", target, got, want)
		}
	}
	if got := m.TargetConfigFor("").ActionType; got != "first" {
		t.Errorf("TargetConfigFor(\"\") = %q", got)
	}
	if got := m.TargetConfigFor("lightning__recordpage").ActionType; got != "second" {
		t.Errorf("TargetConfigFor(record) = %q", got)
	}
	if got := m.TargetConfigFor("lightning__Tab"); got.ActionType != "" || got.Targets != nil {
		t.Errorf("TargetConfigFor(unknown) = %+v", got)
	}
}

func TestSplitAndTrimLists(t *testing.T) {
	if got := splitCommaList(""); got != nil {
		t.Errorf("empty = %v", got)
	}
	if got := splitCommaList(" a, ,b ,"); strings.Join(got, "|") != "a|b" {
		t.Errorf("split = %q", got)
	}
	if got := trimStringList([]string{" x ", "", "  "}); strings.Join(got, "|") != "x" {
		t.Errorf("trim = %q", got)
	}
}
