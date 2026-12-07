package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
)

func TestG2ContactSearchNative(t *testing.T) {
	const family = "testdata/conformance/g2p_contact_search"
	const pages = "testdata/conformance/g2p_contact_pages"
	pagesRows := readReleaseGateTSV(t, filepath.Join(pages, "org.tsv"), "api,route,actor,observation")
	if len(pagesRows) != 19*6 {
		t.Fatalf("expected six native page rows per source API, got %d", len(pagesRows))
	}
	const evidence = "internal/apextest/" + family + "/org.tsv"
	rows := readReleaseGateTSV(t, filepath.Join(family, "org.tsv"), "api,route,actor,observation")
	if len(rows) != 19*4 {
		t.Fatalf("expected four native rows per source API, got %d", len(rows))
	}
	classes := make(map[string]string)
	for _, name := range []string{"G2QLive", "G2QSuggest", "G2QRows"} {
		classes[name] = readTestFile(t, filepath.Join(family, name+".cls"))
	}
	metadata := make(map[string]string)
	for object, sharing := range map[string]string{"Contact": "ControlledByParent", "Account": "Private", "Case": "Private", "Opportunity": "Private"} {
		metadata["objects/"+object+"/"+object+".object-meta.xml"] = "<CustomObject><sharingModel>" + sharing + "</sharingModel><externalSharingModel>" + sharing + "</externalSharingModel></CustomObject>"
	}
	metadata["roles/VisSenior.role-meta.xml"] = "<Role><name>VisSenior</name></Role>"
	metadata["roles/VisJunior.role-meta.xml"] = "<Role><name>VisJunior</name><parentRole>VisSenior</parentRole></Role>"
	metadata["classes/G2PageRead.cls"] = readTestFile(t, filepath.Join(pages, "G2PageRead.cls"))
	metadata["classes/G2PageRead.cls-meta.xml"] = "<ApexClass><apiVersion>50.0</apiVersion><status>Active</status></ApexClass>"
	observerSetup := readTestFile(t, filepath.Join(family, "observer.apex"))
	seed := readTestFile(t, filepath.Join(family, "seed.apex"))
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			for _, kind := range []string{"Single", "List"} {
				// Deploy only this API's pages into this row's project.
				page := fmt.Sprintf("pages/G2%s%d.page", kind, version)
				metadata[page] = readTestFile(t, filepath.Join(pages, "G2"+kind+".page"))
				metadata[page+"-meta.xml"] = "<ApexPage><apiVersion>" + api + "</apiVersion><label>G2 " + kind + "</label></ApexPage>"
				defer delete(metadata, page)
				defer delete(metadata, page+"-meta.xml")
			}
			index := contentChildIndex(t, api, metadata, classes)
			org := capturedFixtureOrg(t, index, api)
			template := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
			machine := template.newMachine()
			p, err := project.Load(index.Project.Root)
			if err != nil {
				t.Fatal(err)
			}
			visualforce.SetVMRenderEnvironment(machine, p)
			defer visualforce.ClearVMRenderEnvironment(machine)
			execute := func(source string) []string {
				t.Helper()
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				result, err := machine.Execute(program)
				if err != nil {
					t.Fatal(err)
				}
				return result.Debug
			}
			owner := machine.Org.Objects["User"].Records[storage.DefaultUserID]
			machine.SetCurrentUser(owner)
			execute(observerSetup)
			var observer storage.Record
			for _, user := range machine.Org.Objects["User"].Records {
				if last, _ := user.GetField("LastName"); last.String == "GateObserver" {
					observer = user
				}
			}
			if owner.ID == "" || observer.ID == "" || owner.ID == observer.ID {
				t.Fatal("missing distinct creator and observer")
			}
			execute(seed)
			contacts := make(map[string]storage.ID)
			for _, record := range machine.Org.Objects["Contact"].Records {
				last, _ := record.GetField("LastName")
				contacts[last.String] = record.ID
			}
			readable, hidden := contacts["Indexed Read"], contacts["Indexed Hidden"]
			if readable == "" || hidden == "" {
				t.Fatal("missing native seed controls")
			}
			seen := map[[2]string]bool{}
			for i, row := range rows {
				if row[0] != api {
					continue
				}
				route, actor, want := row[1], row[2], row[3]
				key := [2]string{route, actor}
				if seen[key] {
					t.Fatalf("repeated route and actor %v", key)
				}
				seen[key] = true
				class := map[string]string{"live": "G2QLive", "suggest": "G2QSuggest"}[route]
				user := map[string]storage.Record{"owner": owner, "viewer": observer}[actor]
				if class == "" || user.ID == "" {
					t.Fatalf("unknown capture row %v", row)
				}
				machine.SetCurrentUser(user)
				got := strings.Join(execute(fmt.Sprintf("System.debug(%s.observe('%s','%s'));", class, readable, hidden)), ";")
				if got != want {
					t.Errorf("NATIVE committed Contact visibility %s:%d apex-rest/%s/%s %s: got %q, want %q", evidence, i+2, route, actor, api, got, want)
				}
			}
			if len(seen) != 4 {
				t.Fatal("missing search route or actor")
			}
			seenPages := map[[2]string]bool{}
			for i, row := range pagesRows {
				if row[0] != api {
					continue
				}
				route, actor, want := row[1], row[2], row[3]
				key := [2]string{route, actor}
				if seenPages[key] {
					t.Fatalf("repeated page and actor %v", key)
				}
				seenPages[key] = true
				user := map[string]storage.Record{"owner": owner, "viewer": observer}[actor]
				page := "Single"
				target := readable
				switch route {
				case "SingleRead":
				case "SingleHidden":
					target = hidden
				case "List":
					page = "List"
				default:
					t.Fatal("unknown page", route)
				}
				if user.ID == "" {
					t.Fatal("unknown page actor", actor)
				}
				machine.SetCurrentUser(user)
				body := fmt.Sprintf(`RestRequest request = new RestRequest();
request.addParameter('v','%d');
request.addParameter('page','%s');
request.addParameter('id','%s');
RestContext.request=request;
System.debug(G2PageRead.observe());`, version, page, target)
				got := strings.Join(execute(body), ";")
				if got != want {
					t.Errorf("NATIVE rendered Contact visibility internal/apextest/%s/org.tsv:%d apex-rest/getContent/%s/%s %s: got %q, want %q", pages, i+2, route, actor, api, got, want)
				}
			}
			if len(seenPages) != 6 {
				t.Fatal("missing page route or actor")
			}

		})
	}
}
