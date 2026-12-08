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
		if len(keys.Set) != tc.count {
			t.Errorf("API %s: got %d Network fields, want %d", tc.api, len(keys.Set), tc.count)
		}
		if _, found := fields.Map[mapKey(String(tc.present))]; !found {
			t.Errorf("API %s: missing %s", tc.api, tc.present)
		}
		if tc.absent != "" {
			if _, found := fields.Map[mapKey(String(tc.absent))]; found {
				t.Errorf("API %s: unexpected %s", tc.api, tc.absent)
			}
		}
	}
}
