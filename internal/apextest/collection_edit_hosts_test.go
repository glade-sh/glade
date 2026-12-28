package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// These are local adapter checks against the anonymous answers, not captures
// of the host transports.
// NATIVE testdata/conformance/collection_edits/org.tsv anonymous 68.0
// NATIVE testdata/conformance/collection_member_identity/org.tsv:6-73 anonymous 68.0
// NATIVE testdata/conformance/collection_id_members/org.tsv:6-113 anonymous 68.0
func CollectionEditChecks(t *testing.T, dir string) map[string][2]string {
	t.Helper()
	rows := readRouteRows(t, dir)
	out := map[string][2]string{}
	calls := map[string]string{
		"converted":     "BoxedKeys.converted()",
		"swapped":       "BoxedKeys.swapped()",
		"byObject":      "KeyChanges.byObject()",
		"maps":          "BulkControls.maps()",
		"lists":         "BulkControls.lists()",
		"onTrue3Clear":  "CompareChanges.probe(true,3,'clear')",
		"onFalse3Clear": "CompareChanges.probe(false,3,'clear')",
		"onClear":       "FailureNames.probe('clear')",
	}
	if filepath.Base(dir) == "collection_member_identity" {
		calls = map[string]string{
			"pairs":        "CopyNumbers.pairs()",
			"more":         "CopyNumbers.more()",
			"fractions":    "CopyNumbers.fractions()",
			"initial":      "NullMember.initial()",
			"later":        "NullMember.later()",
			"forms":        "ShortKey.forms()",
			"edits":        "ShortKey.edits()",
			"keys":         "ShortKey.keys()",
			"liveKeys":     "KeyMembership.check(true)",
			"ownKeys":      "KeyMembership.check(false)",
			"together":     "KeyMembership.together()",
			"boxedPairs":   "BoxedMembers.boxedPairs()",
			"typedMembers": "BoxedMembers.typedMembers()",
		}
	}
	if filepath.Base(dir) == "collection_id_members" {
		calls = map[string]string{
			"direct":    "IdSetEdits.direct()",
			"live":      "IdSetEdits.live()",
			"repeats":   "IdListCopies.repeats()",
			"mixed":     "IdListCopies.mixed()",
			"typed":     "IdListCopies.typed()",
			"lists":     "NestedIdKeys.lists()",
			"nested":    "NestedIdKeys.nested()",
			"boxed":     "NestedIdKeys.boxed()",
			"views":     "IdTransfers.views()",
			"sources":   "IdTransfers.sources()",
			"reads":     "IdTransfers.reads()",
			"numbers":   "SetArguments.numbers()",
			"byId":      "CopiedText.byId()",
			"byText":    "CopiedText.byText()",
			"copying":   "TextAccess.copying()",
			"casting":   "TextAccess.casting()",
			"spelling":  "KeyText.spelling()",
			"displayed": "KeyText.displayed()",
		}
	}
	for id, call := range calls {
		r := routeRowFor(t, rows, id, "68.0").fields
		body, fault := call+";", r["outcome"]
		if r["success"] == "True" {
			body = fmt.Sprintf("System.assertEquals('%s', 'got ' + %s);", strings.ReplaceAll(fault, "'", "\\'"), call)
			fault = ""
		}
		out[id] = [2]string{body, fault}
	}
	return out
}

func TestCollectionEditHostRoutes(t *testing.T) {
	for _, family := range []string{"collection_edits", "collection_member_identity", "collection_id_members"} {
		t.Run(family, func(t *testing.T) {
			checkCollectionHost(t, filepath.Join("testdata", "conformance", family))
		})
	}
}

func checkCollectionHost(t *testing.T, dir string) {
	t.Helper()
	checks := CollectionEditChecks(t, dir)
	f := newRouteRowsFixture(t, dir, "68.0", func(root string) {
		var body strings.Builder
		body.WriteString("public with sharing class EditHost {\n")
		for id, check := range checks {
			fmt.Fprintf(&body, "@AuraEnabled public static void lwc_%s() { %s }\n", id, check[0])
			fmt.Fprintf(&body, "public PageReference vf_%s() { %s return null; }\n", id, check[0])
		}
		path := filepath.Join(root, "force-app/main/default/classes/EditHost.cls")
		writeFile(t, path, body.String()+"}\n")
		writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>`)
	})
	inBothTiers(t, func(t *testing.T) {
		for id, check := range checks {
			for _, host := range []string{"lwc", "vf"} {
				t.Run(host+"/"+id, func(t *testing.T) {
					machine, release := f.rowMachine()
					defer release()
					var got vm.UIInvocationResult
					var err error
					if host == "lwc" {
						got, err = machine.InvokeLWCMethod("EditHost", "lwc_"+id, nil)
					} else {
						got, err = machine.InvokeVisualforceAction("EditHost", "vf_"+id, "/apex/EditHost", nil)
					}
					fault := ""
					if got.Error != nil {
						fault = got.Error.ExceptionTypeName() + ": " + got.Error.Message
					}
					if err != nil || got.Success != (check[1] == "") || fault != check[1] {
						t.Errorf("success=%v fault=%q err=%v, want fault %q", got.Success, fault, err, check[1])
					}
				})
			}
		}
	})
}
