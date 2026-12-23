package apextest

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

// NATIVE the two fields of a semi-join must hold Ids of the same object
// internal/apextest/testdata/conformance/semi_join_targets/org.tsv anonymous 50.0, 60.0-62.0, 67.0, 68.0
func TestSemiJoinTargetsNativeConformance(t *testing.T) {
	runSemiJoinFixture(t, "testdata/conformance/semi_join_targets", nil)
}

// NATIVE a group of a territory holds the Id of the territory
// internal/apextest/testdata/conformance/semi_join_territory/org.tsv anonymous 50.0, 62.0, 67.0, 68.0
func TestSemiJoinTerritoryGroupNativeConformance(t *testing.T) {
	runSemiJoinFixture(t, "testdata/conformance/semi_join_territory", map[string]string{
		"aDesc": "the describe result of Group.RelatedId does not name Territory2 yet",
	})
}

// A semi-join on territories still fails in an org without them.
func TestSemiJoinTerritoryNeedsFeature(t *testing.T) {
	root := emptyProjectAtAPI(t, "68.0")
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"orgName": "Plain", "edition": "Developer"}`)
	index := loadTestIndex(t, root)
	got := accessModeOutcome(t, index, "List<SObject> r=[SELECT Id FROM Group WHERE RelatedId IN (SELECT Id FROM Territory2)]; System.debug('OBS|ok');", "68.0")
	if !strings.Contains(got, "Territory2") {
		t.Fatalf("outcome = %s, want an unknown object", got)
	}
}

func runSemiJoinFixture(t *testing.T, fixture string, gaps map[string]string) {
	rows := func(name string) (out [][]string) {
		for _, line := range strings.Split(strings.TrimSpace(readTestFile(t, filepath.Join(fixture, name))), "\n")[1:] {
			cells := strings.Split(line, "\t")
			var text string
			if err := json.Unmarshal([]byte(cells[len(cells)-1]), &text); err != nil {
				t.Fatal(err)
			}
			cells[len(cells)-1] = text
			out = append(out, cells)
		}
		return out
	}
	source := map[string]string{}
	for _, row := range rows("cases.tsv") {
		source[row[0]] = row[1]
	}
	indexes := map[string]typesys.Index{}
	for _, row := range rows("org.tsv") {
		if gaps[row[0]] != "" {
			continue
		}
		if _, loaded := indexes[row[1]]; !loaded {
			root := emptyProjectAtAPI(t, row[1])
			if shape, err := os.ReadFile(filepath.Join(fixture, "project-scratch-def.json")); err == nil {
				writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(shape))
			}
			objects := filepath.Join(fixture, "objects")
			if err := filepath.WalkDir(objects, func(path string, entry fs.DirEntry, err error) error {
				if errors.Is(err, fs.ErrNotExist) {
					return nil // The rows need no object of their own.
				}
				if err != nil || entry.IsDir() {
					return err
				}
				data, err := os.ReadFile(path)
				relative, _ := filepath.Rel(objects, path)
				writeFile(t, filepath.Join(root, "force-app/main/default/objects", relative), string(data))
				return err
			}); err != nil {
				t.Fatal(err)
			}
			indexes[row[1]] = loadTestIndex(t, root)
		}
		index := indexes[row[1]]
		runConformanceSubtestParallel(t, row[0]+"/"+row[1], func(t *testing.T) {
			if source[row[0]] == "" {
				t.Fatal("no source")
			}
			if got := accessModeOutcome(t, index, source[row[0]], row[1]); got != row[2] {
				t.Fatalf("native = %s\n glade = %s", row[2], got)
			}
		})
	}
}

// MERGE-BASE PIN: the project has no metadata for these objects, so the types
// of their fields are only guessed from the source. A semi-join on them
// compiles, as it does with the package installed.
func TestSemiJoinOnUndeclaredObjectsCompiles(t *testing.T) {
	for name, use := range map[string]string{
		"read":       "static Id use(OBJ i) { return i.FLD; }",
		"assigned":   "static void use(OBJ i, Id v) { i.FLD = v; }",
		"text":       "static SObject use() { return new OBJ(FLD = '001000000000001'); }",
		"otherType":  "static SObject use(Contact c) { return new OBJ(FLD = c.Id); }",
		"namedField": "static SObject use(Account a) { return new OBJ(FLD = a.Name); }",
	} {
		for _, names := range [][2]string{{"pkg__Invoice__c", "pkg__Account__c"}, {"Invoice__c", "Account__c"}, {"Contact", "pkg__Account__c"}} {
			t.Run(name+"/"+names[0], func(t *testing.T) {
				root := emptyProjectAtAPI(t, "68.0")
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
				code := strings.NewReplacer("OBJ", names[0], "FLD", names[1]).Replace("public class Q {\n" + use + `
static List<SObject> inner() { return [SELECT Id FROM Account WHERE Id IN (SELECT FLD FROM OBJ)]; }
static List<SObject> outer() { return [SELECT Id FROM OBJ WHERE FLD IN (SELECT Id FROM Account)]; }
}`)
				writeFile(t, filepath.Join(root, "force-app/main/default/classes/Q.cls"), code)
				writeFile(t, filepath.Join(root, "force-app/main/default/classes/Q.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>`)
				for _, item := range sema.Analyze(loadTestIndex(t, root)).Diagnostics {
					if item.Severity == diagnostic.Error && strings.Contains(item.Message, "semi join") || strings.Contains(item.Message, "same object type") {
						t.Errorf("refused: %s", item.Message)
					}
				}
			})
		}
	}
}

// The metadata of an object says nothing about a standard field it does not
// list: its targets come from the catalog, never from its use in the source.
// NATIVE semi_join_targets/org.tsv caO, evW anonymous 50.0, 60.0-62.0, 67.0, 68.0
func TestSemiJoinTargetsNotGuessedFromSource(t *testing.T) {
	for name, item := range map[string]struct{ object, code string }{
		"owner": {"Case", `static SObject use(Group g) { return new Case(OwnerId = g.Id); }
static List<SObject> outer() { return [SELECT Id FROM Case WHERE OwnerId IN (SELECT Id FROM User)]; }
static List<SObject> inner() { return [SELECT Id FROM User WHERE Id IN (SELECT OwnerId FROM Case)]; }`},
		"activity": {"Event", `static SObject use(Opportunity o) { return new Event(WhatId = o.Id); }
static List<SObject> outer() { return [SELECT Id FROM Event WHERE WhatId IN (SELECT Id FROM Account)]; }`},
		"custom": {"Invoice__c", `static SObject use(Contact c) { return new Invoice__c(Account__c = c.Id); }
static List<SObject> outer() { return [SELECT Id FROM Invoice__c WHERE Account__c IN (SELECT Id FROM Account)]; }`},
	} {
		t.Run(name, func(t *testing.T) {
			root := emptyProjectAtAPI(t, "68.0")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
			writeFile(t, filepath.Join(root, "force-app/main/default/objects", item.object, item.object+".object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>`+item.object+`</label></CustomObject>`)
			writeFile(t, filepath.Join(root, "force-app/main/default/classes/Q.cls"), "public class Q {\n"+item.code+"\n}")
			writeFile(t, filepath.Join(root, "force-app/main/default/classes/Q.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>`)
			for _, found := range sema.Analyze(loadTestIndex(t, root)).Diagnostics {
				if found.Severity == diagnostic.Error && strings.Contains(found.Message, "semi join") {
					t.Errorf("refused: %s", found.Message)
				}
			}
		})
	}
}
