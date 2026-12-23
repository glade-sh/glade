package sema

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

const customFeedFixture = "../vm/testdata/conformance/custom_feed_object"

func TestCustomFeedObjectNativeRows(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(customFeedFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	ran := 0
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		cols := strings.Split(line, "\t")
		id, api, route, compiled, outcome := cols[0], cols[1], cols[2], strings.EqualFold(cols[3], "true"), cols[5]
		if route != "saved" {
			continue
		}
		ran++
		t.Run(id+"/"+api, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(customFeedFixture, id+".json"))
			if err != nil {
				t.Fatal(err)
			}
			var source struct{ Name, Class string }
			if err := json.Unmarshal(data, &source); err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			classes := filepath.Join(root, "force-app/main/default/classes")
			if err := os.MkdirAll(classes, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.CopyFS(filepath.Join(root, "force-app"), os.DirFS(filepath.Join(customFeedFixture, "force-app"))); err != nil {
				t.Fatal(err)
			}
			writeSemaFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			path := filepath.Join(classes, source.Name+".cls")
			writeSemaFile(t, path, source.Class)
			writeSemaFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			s, err := schema.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			result := Analyze(typesys.Build(p, s))
			if compiled {
				if result.HasErrors() {
					t.Fatalf("native compiles: %v", result.Diagnostics)
				}
				return
			}
			_, want, _ := strings.Cut(outcome, ": ")
			for _, d := range result.Diagnostics {
				if strings.EqualFold(d.NativeMessage, want) || strings.Contains(strings.ToLower(d.Message), strings.ToLower(want)) {
					return
				}
			}
			t.Fatalf("want %q: %v", want, result.Diagnostics)
		})
	}
	if ran != 24 {
		t.Fatalf("ran %d captured saved rows", ran)
	}
}

// The feed type follows its object into the project namespace, and exists only
// while the object enables feeds.
func TestCustomFeedObjectNamespaceAndOptIn(t *testing.T) {
	for _, tc := range []struct {
		name, feeds string
		exists      bool
	}{{"enabled", "<enableFeeds>true</enableFeeds>", true}, {"disabled", "<enableFeeds>false</enableFeeds>", false}, {"absent", "", false}} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			classes := filepath.Join(root, "force-app/main/default/classes")
			object := filepath.Join(root, "force-app/main/default/objects/Sfx__c")
			for _, dir := range []string{classes, object} {
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			writeSemaFile(t, filepath.Join(root, "sfdx-project.json"), `{"namespace":"zz","sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeSemaFile(t, filepath.Join(object, "Sfx__c.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Sfx</label>`+tc.feeds+`</CustomObject>`)
			path := filepath.Join(classes, "Uses.cls")
			writeSemaFile(t, path, `public class Uses { public static void run() {
	List<Sfx__Feed> a = [SELECT Id, ParentId, Parent.Name FROM Sfx__Feed];
	List<zz__Sfx__Feed> b = [SELECT Id FROM zz__Sfx__Feed];
} }`)
			writeSemaFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`)
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			s, err := schema.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			result := Analyze(typesys.Build(p, s))
			if tc.exists {
				if result.HasErrors() {
					t.Fatalf("diagnostics: %v", result.Diagnostics)
				}
				return
			}
			for _, d := range result.Diagnostics {
				if strings.Contains(d.Message, "Invalid type: Sfx__Feed") {
					return
				}
			}
			t.Fatalf("want Invalid type: Sfx__Feed: %v", result.Diagnostics)
		})
	}
}
