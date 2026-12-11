package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

const partnerAccountActivationFamily = "testdata/conformance/partner_account_activation"

func TestPartnerAccountActivationContactOwnerNativeConformance(t *testing.T) {
	for _, api := range []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			index := partnerAccountActivationIndex(t, api)
			run := Run(index, Options{
				SelectedClasses: []string{"PartnerAccountActivationTest"},
				SelectedMethod:  "observe", NoDiskCache: true, Parallelism: 1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("expected an asserted observation: %+v", run.Summary())
			}
			message := run.Suites[0].Cases[0].Problem.Message
			_, observation, ok := strings.Cut(message, "Assertion Failed: F6|")
			if !ok {
				t.Fatalf("fixture did not complete: %s", message)
			}
			want := partnerAccountActivationObservations(t, api, "istest")
			if observation != strings.Join(want, "|") {
				t.Errorf("Glade=%s native=%v", observation, want)
			}
		})
	}
}

func TestPartnerAccountUpdateNameWithPartnerFlagSelected(t *testing.T) {
	index := partnerAccountActivationIndex(t, "67.0")
	run := Run(index, Options{
		SelectedClasses: []string{"PartnerAccountActivationTest"},
		SelectedMethod:  "updateNameWithPartnerFlagSelected", NoDiskCache: true, Parallelism: 1,
	})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("expected one test case, got %+v", run.Summary())
	}
	if problem := run.Suites[0].Cases[0].Problem; problem != nil {
		t.Fatal(problem.Message)
	}
	if summary := run.Summary(); !summary.OK() || summary.Passed != 1 {
		t.Fatalf("expected one passing test case, got %+v", summary)
	}
}

func TestPartnerAccountActivationRequiresWriteAccess(t *testing.T) {
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			copyTree(t, filepath.Join(partnerAccountActivationFamily, "private-write"), filepath.Join(root, "force-app/main/default"), api)
			copyTree(t, filepath.Join(partnerAccountActivationFamily, "project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"), api)

			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{"PrivateActivationTest"},
				NoDiskCache:     true, Parallelism: 1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one test case, got %+v", run.Summary())
			}
			if problem := run.Suites[0].Cases[0].Problem; problem != nil {
				t.Fatal(problem.Message)
			}
			if summary := run.Summary(); !summary.OK() || summary.Passed != 1 {
				t.Fatalf("expected one passing test case, got %+v", summary)
			}
		})
	}
}

func TestPartnerAccountActivationAnonymousNativeConformance(t *testing.T) {
	source, err := os.ReadFile(filepath.Join(partnerAccountActivationFamily, "observe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	org := orgFromIndexLazy(partnerAccountActivationIndex(t, "67.0"))

	// Seed the captured anonymous rows under the executing administrator. The
	// external owner's profile links them to the Partner Community license.
	var partnerProfile storage.ID
	for id, profile := range org.Objects["Profile"].Records {
		if profile.Fields["Name"].String == "Partner Community User" {
			partnerProfile = id
			break
		}
	}
	if partnerProfile == "" {
		t.Fatal("missing Partner Community profile")
	}
	const partnerID storage.ID = "005000000000101"
	users := org.Objects["User"]
	users.PutRecord(partnerID, storage.Record{ID: partnerID, Object: "User", Fields: map[string]storage.Value{"ProfileId": storage.IDValue(partnerProfile)}})
	org.Objects["User"] = users

	accounts := org.Objects["Account"]
	contacts := org.Objects["Contact"]
	names := []string{"F6 Probe Blocked", "F6 Probe Allowed", "F6 Probe Empty"}
	for i, id := range []storage.ID{"001000000000101", "001000000000102", "001000000000103"} {
		accounts.PutRecord(id, storage.Record{ID: id, Object: "Account", System: storage.SystemFields{OwnerID: storage.DefaultUserID}, Fields: map[string]storage.Value{"Name": storage.StringValue(names[i])}})
	}
	for _, row := range []struct{ id, parent, owner storage.ID }{
		{"003000000000101", "001000000000101", partnerID},
		{"003000000000102", "001000000000102", storage.DefaultUserID},
	} {
		contacts.PutRecord(row.id, storage.Record{ID: row.id, Object: "Contact", System: storage.SystemFields{OwnerID: row.owner}, Fields: map[string]storage.Value{"AccountId": storage.IDValue(row.parent), "LastName": storage.StringValue("Contact")}})
	}
	org.Objects["Account"], org.Objects["Contact"] = accounts, contacts

	for _, api := range []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			machine := vm.New(nil)
			seed := org.CloneRuntimeFrozenDefinition()
			machine.SetOrg(&seed)
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			want := partnerAccountActivationObservations(t, api, "anonymous")
			for i := range want {
				want[i] = "F6ANON|" + names[i] + "|" + want[i]
			}
			if strings.Join(result.Debug, "\n") != strings.Join(want, "\n") {
				t.Errorf("Glade=%v native=%v", result.Debug, want)
			}
		})
	}
}

func partnerAccountActivationIndex(t *testing.T, api string) typesys.Index {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
	copyTree(t, filepath.Join(partnerAccountActivationFamily, "project"), filepath.Join(root, "force-app/main/default"), api)
	copyTree(t, filepath.Join(partnerAccountActivationFamily, "project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"), api)

	index := loadTestIndex(t, root)
	if len(index.Types) != 1 || index.Types[0].EffectiveAPIVersion != api {
		t.Fatalf("expected one fixture class at API %s, got %+v", api, index.Types)
	}
	return index
}

func partnerAccountActivationObservations(t *testing.T, api, route string) []string {
	t.Helper()
	rows := readNativeTSV(t, filepath.Join(partnerAccountActivationFamily, "org.tsv"))
	var observations []string
	for _, row := range rows {
		if row["api"] != api || row["route"] != route {
			continue
		}
		outcome := row["outcome"]
		if status := row["statusCode"]; status != "-" {
			outcome += "/" + status
		}
		observations = append(observations, outcome+"/"+row["isPartner"])
	}
	if len(observations) != 3 {
		t.Fatalf("expected three native rows at API %s for %s, got %v", api, route, observations)
	}
	return observations
}
