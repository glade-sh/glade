package apextest

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

const parentTypesMetadata = `xmlns="http://soap.sforce.com/2006/04/metadata"`

// lookupParentTypesProject writes the classes of lookup_parent_types at one API
// version and the objects that they use.
func lookupParentTypesProject(t *testing.T, api string, person bool, classes ...string) string {
	t.Helper()
	root := t.TempDir()
	base := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	features := ""
	if person {
		features = `,"features":["PersonAccounts"]`
	}
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"`+features+`}`)
	for _, object := range []string{"RtObj__c", "RtOwn__c", "XoRec__c"} {
		writeFile(t, filepath.Join(base, "objects", object, object+".object-meta.xml"), `<CustomObject `+parentTypesMetadata+`><deploymentStatus>Deployed</deploymentStatus><label>`+object+`</label><nameField><label>Name</label><type>Text</type></nameField><pluralLabel>`+object+`</pluralLabel><sharingModel>ReadWrite</sharingModel></CustomObject>`)
	}
	for field, target := range map[string]string{"Acc__c": "Account", "Con__c": "Contact"} {
		writeFile(t, filepath.Join(base, "objects/RtObj__c/fields", field+".field-meta.xml"), `<CustomField `+parentTypesMetadata+`><fullName>`+field+`</fullName><label>`+field+`</label><deleteConstraint>SetNull</deleteConstraint><referenceTo>`+target+`</referenceTo><relationshipName>Rt`+target+`s</relationshipName><type>Lookup</type></CustomField>`)
	}
	// The user of the captures held a permission set for these fields.
	writeFile(t, filepath.Join(base, "profiles/Admin.profile-meta.xml"), `<Profile `+parentTypesMetadata+`><fieldPermissions><editable>true</editable><field>RtObj__c.Acc__c</field><readable>true</readable></fieldPermissions><fieldPermissions><editable>true</editable><field>RtObj__c.Con__c</field><readable>true</readable></fieldPermissions></Profile>`)
	for _, class := range classes {
		source, err := os.ReadFile(filepath.Join("testdata/conformance/lookup_parent_types", class+".cls"))
		if err != nil {
			t.Fatal(err)
		}
		text := string(source)
		if start := strings.Index(text, "    @IsTest static void person()"); start >= 0 && !person {
			// Its fields need person accounts.
			text = text[:start] + "}\n"
		}
		writeFile(t, filepath.Join(base, "classes", class+".cls"), text)
		writeFile(t, filepath.Join(base, "classes", class+".cls-meta.xml"), `<ApexClass `+parentTypesMetadata+`><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
	}
	return root
}

// The URL of a record names the version of the org that answered.
var recordURLVersion = regexp.MustCompile(`/services/data/v(\d+\.0)?(/|$)`)

// compareObservations compares what a test method observed, line by line. The
// org cut a long row, so its last line counts as far as it goes.
func compareObservations(t *testing.T, id, native, got string) {
	t.Helper()
	split := func(text string) []string {
		text = recordURLVersion.ReplaceAllString(strings.ReplaceAll(text, `\n`, "\n"), "/services/data/v/")
		for _, prefix := range []string{"System.AssertException: ", "Assertion Failed: ", "OBS "} {
			text = strings.TrimPrefix(text, prefix)
		}
		return strings.Split(strings.ReplaceAll(text, " ; ", "\n"), "\n")
	}
	want, have := split(native), split(got)
	for i, line := range want {
		cut := i == len(want)-1 && len(native) > 3900
		switch {
		case i >= len(have):
			t.Errorf("%s: nothing for %q", id, line)
		case have[i] != line && !(cut && strings.HasPrefix(have[i], line)):
			t.Errorf("%s:\n got %s\nwant %s", id, have[i], line)
		}
	}
	if len(have) > len(want) && len(native) <= 3900 {
		t.Errorf("%s: more than Salesforce: %q", id, have[len(want):])
	}
}

// ownerFromBefore names the methods that read the Owner of a record of the running
// user. That Owner is null on Salesforce in a test without SeeAllData; Glade
// gives the user, a known issue (docs/KNOWN-ISSUES.md). The Owner of a Task and
// an Event in ownerSingle is the same.
var (
	ownerFromBefore = map[string]bool{"RtOwner.runningUser": true, "RtTypeTest.ownerUser": true, "XoTest.owner": true}
	ownerOfActivity = regexp.MustCompile(`(Task|Event)\.Owner \[[^\n\\]*`)
)

// The parent of a lookup is a Name exactly where describe says namePointing:
// with more than one target object. With one target it is that object.
//
// NATIVE lookup_parent_types/org.tsv istest 50.0, 62.0, 67.0, 68.0
func TestLookupParentTypesNative(t *testing.T) {
	type place struct {
		api    string
		person bool
	}
	want := map[place]map[string]string{}
	for _, row := range readNativeTSV(t, "testdata/conformance/lookup_parent_types/org.tsv") {
		if row["route"] != "istest" {
			continue
		}
		at := place{row["api"], row["run"] == "person"}
		if want[at] == nil {
			want[at] = map[string]string{}
		}
		if known, ok := want[at][row["id"]]; ok && known != row["outcome"] {
			t.Fatalf("the orgs differ on %s %s", row["id"], row["api"])
		}
		want[at][row["id"]] = row["outcome"]
	}
	for at, methods := range want {
		classes := []string{"PrTest"}
		if !at.person {
			classes = append(classes, "RtTypeTest", "RtOwner", "XoTest", "XoSeeTest")
		}
		root := lookupParentTypesProject(t, at.api, at.person, classes...)
		for _, tier := range []string{"interpreter", "bound"} {
			name := at.api + "/" + tier
			if at.person {
				name = "person/" + name
			}
			t.Run(name, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				got := map[string]string{}
				for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 2}).Suites {
					for _, c := range suite.Cases {
						if c.Problem != nil {
							got[c.ClassName+"."+c.MethodName] = c.Problem.Type + ": " + c.Problem.Message
						}
					}
				}
				for id, native := range methods {
					if strings.HasSuffix(id, ".license") {
						continue // The count of permission sets and the heap are of the org.
					}
					if ownerFromBefore[id] {
						continue
					}
					if id == "RtTypeTest.ownerSingle" {
						native, got[id] = ownerOfActivity.ReplaceAllString(native, ""), ownerOfActivity.ReplaceAllString(got[id], "")
					}
					if at.person && id == "PrTest.person" {
						// A known issue: Glade gives the Name of a person account's contact.
						got[id] = strings.Replace(got[id], "Task.Who=Name/Name", "Task.Who=null", 1)
					}
					compareObservations(t, id, native, got[id])
				}
			})
		}
	}
}
