package server

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The upsert of an object with a trigger and without a flow refuses the parent
// that no record holds as the one without a trigger does, for a list, a single
// record and Bulk API 2.0, also for a user who does not see every record.
// NATIVE collection_parent_and_flow_text/org.tsv upsertOld.CpRow__c.never18.* and
// upsert_single_parent/org.tsv user.lookup.visibleRecord.never.
func TestUpsertWithTriggerAsksForTheParent(t *testing.T) {
	source := t.TempDir()
	if err := os.CopyFS(source, os.DirFS(upsertParentDir+"source")); err != nil {
		t.Fatal(err)
	}
	trigger := filepath.Join(source, "force-app/main/default/triggers/CpMark.trigger")
	writeServerTestFile(t, trigger, "trigger CpMark on CpRow__c (before update) { for (CpRow__c row : Trigger.new) row.Mode__c = 'ran'; }")
	writeServerTestFile(t, trigger+"-meta.xml", `<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexTrigger>`)
	h := newParentHost(t, source)
	user := addUpsertParentUser(t, h)
	never := h.missing["CpPar__c"]["never18"]
	for _, caller := range []storage.ID{"", user} {
		for _, route := range []string{"partial", "all", "bulk", "single"} {
			t.Run(fmt.Sprintf("restricted=%t/%s", caller != "", route), func(t *testing.T) {
				h.seq++
				tag := fmt.Sprintf("cp%d-", h.seq)
				owner := ""
				if caller != "" {
					owner = `,"OwnerId":"` + string(caller) + `"`
				}
				parent := h.insert("CpPar__c", `"Name":"`+tag+`parent"`+owner)
				var records, lines []string
				for i, name := range parentRowNames {
					h.insert("CpRow__c", fmt.Sprintf(`"Name":"%s","Key__c":"%s","Par__c":"%s"%s`, tag+name, tag+name, parent, owner))
					sent := parent
					if i == 1 {
						sent = never
					}
					records = append(records, fmt.Sprintf(`{"attributes":{"type":"CpRow__c"},"Key__c":"%s","Name":"%s new","Par__c":"%s"}`, tag+name, tag+name, sent))
					lines = append(lines, tag+name+","+tag+name+" new,"+sent)
				}
				h.user = caller
				var answer string
				want := "stored [one new mode ran, three new mode ran, two]"
				switch route {
				case "bulk":
					answer = h.bulk("67.0", "upsert", "CpRow__c", "Key__c,Name,Par__c", lines)
					if !strings.Contains(answer, "processed 3 failed 1 ") {
						t.Errorf("counts: %s", answer)
					}
				case "single":
					_, answer = h.send("PATCH", "/services/data/v67.0/sobjects/CpRow__c/Key__c/"+tag+"two", "application/json", `{"Name":"`+tag+`two new","Par__c":"`+never+`"}`)
					want = "stored [one, three, two]"
				default:
					if route == "all" {
						want = "stored [one, three, two]"
					}
					_, answer = h.send("PATCH", "/services/data/v67.0/composite/sobjects/CpRow__c/Key__c", "application/json", fmt.Sprintf(`{"allOrNone":%t,"records":[%s]}`, route == "all", strings.Join(records, ",")))
				}
				h.user = ""
				if strings.Count(answer, "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY") != 1 {
					t.Errorf("answer: %s", answer)
				}
				if got := h.stored("CpRow__c", tag); got != want {
					t.Errorf("got  %s\nwant %s\nanswer %s", got, want, answer)
				}
			})
		}
	}
}
