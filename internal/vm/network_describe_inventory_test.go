package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// The Communities Apex capture sorts Network.fields.getMap().keySet() in a
// saved class. Keep one VM and org across source versions to exercise both
// the prepared definition and the cached describe result.
func TestNetworkDescribeFieldInventoryBySourceVersion(t *testing.T) {
	org := storage.NewOrgState()
	org.APIVersion = "68.0"
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, "Communities", "EventLogFile", "NetworksEnabled"})
	machine := New(nil)
	machine.SetOrg(&org)
	machine.currentClass = "NetworkSchemaProbe"
	machine.currentMethod.ClassName = machine.currentClass
	definition := org.Objects["Network"].Definition
	for _, tc := range []struct {
		api     string
		count   int
		present string
		absent  string
	}{
		{"67.0", 82, "PendingSecondaryEmailAddress", "OptionsEmailDomainSubstitutionEnabled"},
		{"50.0", 60, "Name", "OptionsProfileBasedLayoutsForKnowledgeSearchEnabled"},
		{"55.0", 66, "OptionsApexCDNCachingEnabled", "OptionsImageOptimizationCDNEnabled"},
		{"65.0", 78, "OptionsTwilioCallbackApiEnabled", "OptionsSecondaryEmailSenderEnabled"},
		{"68.0", 83, "OptionsEmailDomainSubstitutionEnabled", ""},
		{"50.0", 60, "Name", "OptionsTwilioCallbackApiEnabled"},
	} {
		machine.currentMethod.APIVersion = tc.api
		desc := machine.describeSObjectValue("Network", definition)
		fields := desc.Fields["fields"].Fields["map"]
		keys, _ := machine.sObjectFieldMapCanonicalKeySet(fields)
		if len(keys.Coll.GetSet()) != tc.count {
			t.Errorf("API %s: got %d Network fields, want %d", tc.api, len(keys.Coll.GetSet()), tc.count)
		}
		if _, found := fields.Coll.GetMap()[mapKey(String(tc.present))]; !found {
			t.Errorf("API %s: missing %s", tc.api, tc.present)
		}
		if tc.absent != "" {
			if _, found := fields.Coll.GetMap()[mapKey(String(tc.absent))]; found {
				t.Errorf("API %s: unexpected %s", tc.api, tc.absent)
			}
		}
	}
}

func TestNetworkTokenDescribeConfiguredLabel(t *testing.T) {
	for _, field := range []string{"OptionsSecondaryEmailSenderEnabled", "PendingSecondaryEmailAddress", "VerifiedSecondaryEmailAddress"} {
		const label = "Configured email sender label"
		org := storage.NewOrgState()
		org.APIVersion = "68.0"
		storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, "Communities", "NetworksEnabled"})
		for _, configured := range []bool{false, true} {
			definition, ok := storage.EnsureMutableObjectDefinition(&org, "Network")
			if !ok {
				t.Fatal("missing Network definition")
			}
			if configured {
				fieldType := storage.FieldString
				if field == "OptionsSecondaryEmailSenderEnabled" {
					fieldType = storage.FieldBoolean
				}
				definition.Fields[field] = storage.Field{APIName: field, Label: label, Type: fieldType}
			}
			machine := New(nil)
			machine.SetOrg(&org)
			machine.currentClass = "NetworkProducer"
			machine.currentMethod.ClassName = machine.currentClass
			machine.currentMethod.APIVersion = "68.0"
			fields := machine.describeSObjectValue("Network", *definition).Fields["fields"].Fields["map"]
			token := fields.Coll.GetMap()[mapKey(String(field))]

			machine.currentClass = "NetworkConsumer"
			machine.currentMethod.ClassName = machine.currentClass
			machine.currentMethod.APIVersion = "50.0"
			option := Value{Kind: ValueObject, Type: "Schema.FieldDescribeOptions", Text: "DEFAULT"}
			for _, args := range [][]Value{nil, {option}} {
				desc, _, _, _, err := machine.callSObjectFieldDescribe(token, args, &Result{}, false)
				if !configured && field != "OptionsSecondaryEmailSenderEnabled" {
					ex, ok := err.(*apexThrowError)
					if !ok || ex.value.Type != "SObjectException" || ex.value.Fields["message"].Text != "Field Network."+field+" is inaccessible in this context" {
						t.Errorf("stock %s.getDescribe(%v): got %v", field, args, err)
					}
					continue
				}
				if err != nil || desc.Fields["name"].Text != field {
					t.Errorf("%s.getDescribe(%v), configured %t: name %q, error %v", field, args, configured, desc.Fields["name"].Text, err)
				}
				if configured && desc.Fields["label"].Text != label {
					t.Errorf("configured %s.getDescribe(%v): label %q", field, args, desc.Fields["label"].Text)
				}
			}
			older := machine.describeSObjectValue("Network", *definition).Fields["fields"].Fields["map"]
			if _, found := older.Coll.GetMap()[mapKey(String(field))]; found {
				t.Fatalf("API 50 Network map contains %s", field)
			}
		}
	}
}
