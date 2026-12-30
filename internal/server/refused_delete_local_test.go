package server

import (
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// A delete outside a test, made again without its refused record: which events,
// jobs and records of the first attempt are there afterwards.
// NATIVE apextest/testdata/conformance/flow_refused_delete_effects/real-org.tsv anonymous 62.0 68.0.
func TestRefusedDeleteAttemptOutsideATest(t *testing.T) {
	const dir = "../apextest/testdata/conformance/flow_refused_delete_effects"
	data, err := os.ReadFile(filepath.Join(dir, "real-org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	column := func(name string) int { return slices.Index(strings.Split(lines[0], "\t"), name) }
	if len(lines) != 37 {
		t.Fatalf("%d captured rows, want 36", len(lines)-1)
	}
	for _, line := range lines[1:] {
		row := strings.Split(line, "\t")
		id, api := row[column("id")], row[column("api")]
		mode, shape, _ := strings.Cut(id, "_")
		t.Run(id+"/"+api, func(t *testing.T) {
			s := capturedProjectServer(t, dir, api, nil)
			object, refused := "FeSrc__c", []string{"r0", "r1", "bad2"}
			if mode == "action" {
				object = "FiSrc__c"
			}
			if shape == "all" {
				refused = []string{"bad0", "bad1", "bad2"}
			}
			run := func(body string) {
				t.Helper()
				if got := sendJSON(t, s, "GET", "/services/data/v"+api+"/tooling/executeAnonymous/?anonymousBody="+url.QueryEscape(body), ""); !strings.Contains(got, `"success":true`) {
					t.Fatalf("anonymous: %.400s", got)
				}
			}
			run("insert new PermissionSetAssignment(AssigneeId=UserInfo.getUserId(), PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='FeAccess'].Id);")
			insert := ""
			for _, name := range refused {
				insert += fmt.Sprintf("insert new %s(Name='%s');\n", object, name)
			}
			run(insert)
			run(fmt.Sprintf(`List<SObject> l = Database.query('SELECT Id, Name FROM %s ORDER BY CreatedDate, Id'); FeState.mode = '%s'; String o = FeRun.run(l, '%s'); insert new FeSay__c(Name = 'note', Text__c = o.substringAfter('| after '));`, object, mode, shape))
			var left []string
			note := ""
			for _, record := range s.Org.Objects["FeSay__c"].Records {
				if name, text := record.Fields["Name"].String, record.Fields["Text__c"].String; name == "note" {
					note = text
				} else {
					left = append(left, name+" "+text)
				}
			}
			for _, record := range s.Org.Objects["FeOther__c"].Records {
				left = append(left, "other "+record.Fields["Name"].String)
			}
			slices.Sort(left)
			if got, want := "["+strings.Join(left, " ; ")+"]", row[column("left")]; got != want {
				t.Errorf("left %s, want %s", got, want)
			}
			if _, want, _ := strings.Cut(row[column("outcome")], "| after "); note != want {
				t.Errorf("limits and statics\n%s, want\n%s", note, want)
			}
		})
	}
}

// A delete through the data API runs the flows before the triggers too, like Apex.
func TestDataAPIDeleteRunsFlowsBeforeTriggers(t *testing.T) {
	const dir = "../apextest/testdata/conformance/flow_refused_delete_effects"
	// Each run says how many records it has, and how many logs the flow has made.
	extra := map[string]string{"triggers/FeSrcRun.trigger": `trigger FeSrcRun on FeSrc__c (before delete, after delete) {
		insert new FeOther__c(Name = (Trigger.isBefore ? 'before ' : 'after ') + Trigger.old.size() + ' logs ' + [SELECT COUNT() FROM FeLog__c]);
	}`}
	for _, tc := range []struct {
		name string
		rows []string
		send func(s *Server, ids []string) string
		want []string
		left int
	}{
		{"record", []string{"r0"}, func(s *Server, ids []string) string {
			return sendJSON(t, s, "DELETE", gateBase("62")+"sobjects/FeSrc__c/"+ids[0], "")
		}, []string{"after 1 logs 1", "before 1 logs 1"}, 0},
		{"refused record", []string{"bad0"}, func(s *Server, ids []string) string {
			return sendJSON(t, s, "DELETE", gateBase("62")+"sobjects/FeSrc__c/"+ids[0], "")
		}, nil, 1},
		{"collection", []string{"r0", "bad1", "r2"}, func(s *Server, ids []string) string {
			return sendJSON(t, s, "DELETE", gateBase("62")+"composite/sobjects?allOrNone=false&ids="+strings.Join(ids, ","), "")
		}, []string{"after 2 logs 2", "before 2 logs 2"}, 1},
		{"all or none", []string{"r0", "bad1", "r2"}, func(s *Server, ids []string) string {
			return sendJSON(t, s, "DELETE", gateBase("62")+"composite/sobjects?allOrNone=true&ids="+strings.Join(ids, ","), "")
		}, nil, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := capturedProjectServer(t, dir, "62.0", extra)
			var ids []string
			for _, name := range tc.rows {
				got := sendJSON(t, s, "POST", gateBase("62")+"sobjects/FeSrc__c", `{"Name":"`+name+`"}`)
				_, id, _ := strings.Cut(got, `"id":"`)
				id, _, _ = strings.Cut(id, `"`)
				ids = append(ids, id)
			}
			answer := tc.send(s, ids)
			var seen []string
			for _, record := range s.Org.Objects["FeOther__c"].Records {
				seen = append(seen, record.Fields["Name"].String)
			}
			slices.Sort(seen)
			left := 0
			for _, record := range s.Org.Objects["FeSrc__c"].Records {
				if !record.System.IsDeleted {
					left++
				}
			}
			if !slices.Equal(seen, tc.want) || left != tc.left {
				t.Errorf("triggers saw %q, want %q; %d records left, want %d: %.300s", seen, tc.want, left, tc.left, answer)
			}
		})
	}
}

// capturedProjectServer serves the project of a capture with its Apex at api.
func capturedProjectServer(t *testing.T, dir, api string, extra map[string]string) *Server {
	t.Helper()
	root := t.TempDir()
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	write := func(rel, body string) {
		writeServerTestFile(t, filepath.Join(root, rel), body)
		if kind := map[string]string{".cls": "ApexClass", ".trigger": "ApexTrigger"}[filepath.Ext(rel)]; kind != "" {
			writeServerTestFile(t, filepath.Join(root, rel+"-meta.xml"), `<`+kind+` xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></`+kind+`>`)
		}
	}
	err := filepath.WalkDir(filepath.Join(dir, "force-app"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		write(rel, string(body))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for rel, body := range extra {
		write("force-app/main/default/"+rel, body)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	objects, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(p, objects)
	org := apextest.OrgFromIndex(index)
	org.APIVersion = api
	s := NewWithStoreAndSource(&org, &memoryStore{}, source)
	t.Cleanup(func() { s.Close() })
	s.SetProjectIndex(index)
	return s
}
