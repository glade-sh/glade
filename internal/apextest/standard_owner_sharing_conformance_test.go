package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

var standardOwnerObjects = []string{"Account", "Case", "Opportunity", "Lead", "Contact"}

// NATIVE owner_standard_sharing/org.tsv:2-1345. Each deployment is also
// the baseline for the next object. Compare both runs, including controls.
func TestStandardOwnerSharingNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "owner_standard_sharing")
	type observation struct{ status, message string }
	type stage struct {
		api      string
		deployed int
	}
	byStage := map[stage]map[string]map[string]observation{}
	rows := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
	if len(rows) != 1344 {
		t.Fatalf("got %d rows", len(rows))
	}
	controls := 0
	for _, row := range rows {
		id, api, run := row["id"], row["api"], row["run"]
		class, _, _ := strings.Cut(id, ".")
		obj, baseline := strings.CutPrefix(class, "Baseline")
		if !baseline {
			obj = strings.TrimSuffix(strings.TrimPrefix(class, "Owner"), "Test")
		}
		deployed := slices.Index(standardOwnerObjects, obj)
		if deployed < 0 || row["route"] != "istest" || row["compiled"] != "true" || row["class_api"] != api || (run != "one" && run != "two") {
			t.Fatalf("unexpected row for %s %s", id, api)
		}
		if !baseline {
			deployed++
		}
		key := stage{api, deployed}
		if byStage[key] == nil {
			byStage[key] = map[string]map[string]observation{}
		}
		if byStage[key][id] == nil {
			byStage[key][id] = map[string]observation{}
		}
		if _, dup := byStage[key][id][run]; dup {
			t.Fatalf("duplicate %s %s %s", id, api, run)
		}
		if row["success"] == "Pass" {
			controls++
		}
		byStage[key][id][run] = observation{row["success"], row["outcome"]}
	}
	if controls != 80 || len(byStage) != 24 {
		t.Fatalf("controls=%d stages=%d", controls, len(byStage))
	}
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		for n := 0; n <= len(standardOwnerObjects); n++ {
			t.Run(fmt.Sprintf("%s/deployed%d", api, n), func(t *testing.T) {
				want := byStage[stage{api, n}]
				if len(want) == 0 {
					t.Fatal("missing stage")
				}
				ids := make([]string, 0, len(want))
				for id, pair := range want {
					if len(pair) != 2 {
						t.Fatalf("%s: incomplete pair", id)
					}
					ids = append(ids, id)
				}
				slices.Sort(ids)
				index := loadTestIndex(t, standardOwnerProject(t, dir, api, n, ids))
				for _, tier := range []string{"interpreter", "bound"} {
					t.Run(tier, func(t *testing.T) {
						defer vm.SetBoundTier(tier == "bound")()
						report := Run(index, Options{NoDiskCache: true, Parallelism: 1, SelectedClasses: []string{"OwnerProbe"}})
						seen := map[string]bool{}
						matched := 0
						for _, suite := range report.Suites {
							for _, c := range suite.Cases {
								id := strings.Replace(c.MethodName, "_", ".", 1)
								if seen[id] || want[id] == nil {
									t.Fatalf("unexpected case %q", id)
								}
								seen[id] = true
								got := observation{string(c.Status), ""}
								switch c.Status {
								case testreport.StatusPass:
									got.status = "Pass"
								case testreport.StatusFail:
									got.status = "Fail"
								}
								if c.Problem != nil {
									got.message = c.Problem.Type + ": " + c.Problem.Message
								}
								for run, expected := range want[id] {
									if got != expected {
										t.Errorf("%s %s: %s %q, want %s %q", id, run, got.status, got.message, expected.status, expected.message)
									} else {
										matched++
									}
								}
							}
						}
						t.Logf("%d/%d native rows match", matched, 2*len(ids))
						if len(seen) != len(ids) {
							t.Fatalf("ran %d/%d probes", len(seen), len(ids))
						}
					})
				}
			})
		}
	}
}

func standardOwnerProject(t *testing.T, dir, api string, deployed int, ids []string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":["Communities"],"settings":{"communitiesSettings":{"enableNetworksEnabled":true,"enableOotbProfExtUserOpsEnable":true}}}`)
	write := func(path, body string) { writeFile(t, filepath.Join(root, "force-app/main/default", path), body) }
	for _, obj := range standardOwnerObjects {
		write("objects/"+obj+"/"+obj+".object-meta.xml", `<CustomObject><sharingModel>Private</sharingModel><externalSharingModel>Private</externalSharingModel></CustomObject>`)
	}
	for _, g := range []string{"SourceSet", "SourceInner", "ReaderSet", "ReaderInner", "EditorSet", "TreeSet"} {
		write("groups/"+g+".group-meta.xml", "<Group><doesIncludeBosses>true</doesIncludeBosses><name>"+g+"</name></Group>")
	}
	write("queues/OutsideQueue.queue-meta.xml", `<Queue><doesSendEmailToMembers>false</doesSendEmailToMembers><name>OutsideQueue</name><queueSobject><sobjectType>Case</sobjectType></queueSobject><queueSobject><sobjectType>Lead</sobjectType></queueSobject></Queue>`)
	for role, parent := range map[string]string{"SourceLead": "", "SourceRole": "SourceLead", "SourceChild": "SourceRole", "ReaderRole": "", "EditorRole": "", "ReadTree": "", "ReaderChild": "ReadTree"} {
		if parent != "" {
			parent = "<parentRole>" + parent + "</parentRole>"
		}
		write("roles/"+role+".role-meta.xml", "<Role><caseAccessLevel>Edit</caseAccessLevel><contactAccessLevel>Edit</contactAccessLevel><name>"+role+"</name><opportunityAccessLevel>Edit</opportunityAccessLevel>"+parent+"</Role>")
	}
	for _, obj := range standardOwnerObjects[:deployed] {
		var rules strings.Builder
		rules.WriteString("<SharingRules>")
		for _, r := range [][5]string{
			{"group", "SourceSet", "group", "ReaderSet", "Read"},
			{"group", "SourceSet", "group", "EditorSet", "Edit"},
			{"role", "SourceRole", "role", "ReaderRole", "Read"},
			{"role", "SourceRole", "role", "EditorRole", "Edit"},
			{"role", "SourceRole", "roleAndSubordinates", "ReadTree", "Read"},
			{"roleAndSubordinates", "SourceRole", "group", "TreeSet", "Read"},
		} {
			fmt.Fprintf(&rules, "<sharingOwnerRules><fullName>Grant%s</fullName><accessLevel>%s</accessLevel>", r[3], r[4])
			if obj == "Account" {
				rules.WriteString("<accountSettings><caseAccessLevel>Read</caseAccessLevel><contactAccessLevel>Read</contactAccessLevel><opportunityAccessLevel>Read</opportunityAccessLevel></accountSettings>")
			}
			fmt.Fprintf(&rules, "<label>Grant%[4]s</label><sharedFrom><%[1]s>%[2]s</%[1]s></sharedFrom><sharedTo><%[3]s>%[4]s</%[3]s></sharedTo></sharingOwnerRules>", r[0], r[1], r[2], r[3])
		}
		write("sharingRules/"+obj+".sharingRules-meta.xml", rules.String()+"</SharingRules>")
	}
	var methods strings.Builder
	for _, id := range ids {
		class, method, _ := strings.Cut(id, ".")
		obj := strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(class, "Baseline"), "Owner"), "Test")
		kind, reader := "", ""
		for _, k := range []string{"control", "reader", "linked", "child", "move"} {
			if strings.HasPrefix(method, k) {
				kind, reader = k, strings.TrimPrefix(method, k)
				break
			}
		}
		if kind == "" {
			t.Fatalf("unknown probe %s", id)
		}
		fmt.Fprintf(&methods, "@IsTest static void %s_%s() { probe('%s','%s','%s'); }\n", class, method, obj, kind, reader)
	}
	for _, class := range []string{"OwnerProbe", "ObserveWith", "ObserveWithout"} {
		file := "Observe"
		if class == "OwnerProbe" {
			file = class
		}
		source, err := os.ReadFile(filepath.Join(dir, file+".cls"))
		if err != nil {
			t.Fatal(err)
		}
		write("classes/"+class+".cls", strings.NewReplacer("__CLASS__", class, "__SHARING__", strings.ToLower(strings.TrimPrefix(class, "Observe")), "__METHODS__", methods.String()).Replace(string(source)))
		write("classes/"+class+".cls-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	}
	return root
}
