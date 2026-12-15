package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/watch"
)

func TestRunDevVFReportsRefusedReload(t *testing.T) {
	t.Setenv("GLADE_VISUALFORCE_HTML_USER_ID", string(storage.DefaultUserID))
	root := t.TempDir()
	base := filepath.Join(root, "force-app/main/default")
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeTestFile(t, filepath.Join(base, "pages/ReloadProbe.page"), `<apex:page controller="ReloadProbeController">{!message}</apex:page>`)
	writeTestFile(t, filepath.Join(base, "classes/ReloadProbeController.cls"), `public class ReloadProbeController { public String getMessage() { return 'Working preview'; } }`)
	// Seed the event only in the live preview org, where publication validates its subscriber.
	writeTestFile(t, filepath.Join(root, "data/reload.json"), `{"version":"`+storage.FixtureVersion+`","objects":[{"name":"SyntheticEvent__e","records":[]}]}`)
	trigger := filepath.Join(base, "triggers/SyntheticEventTrigger.trigger")
	writeTestFile(t, trigger, `trigger SyntheticEventTrigger on SyntheticEvent__e (after insert) {}`)
	const validMetadata = `<ApexTrigger><apiVersion>67.0</apiVersion><status>Active</status></ApexTrigger>`
	writeTestFile(t, trigger+"-meta.xml", validMetadata)

	ctx, cancel := context.WithTimeout(t.Context(), devLWCReadyFileTimeout)
	readyPath := filepath.Join(t.TempDir(), "ready.json")
	output := make(devVFReloadOutput, 8)
	done := make(chan int, 1)
	go func() {
		done <- Run(ctx, []string{"dev", "vf", "--project", root, "--addr", "127.0.0.1:0", "--ready-file", readyPath, "--no-progress"}, io.Discard, output)
	}()
	t.Cleanup(func() {
		cancel()
		if code := <-done; code != 0 {
			t.Errorf("dev vf exit code = %d, want 0 on shutdown", code)
		}
	})

	ready := waitForDevLWCReadyFile(t, readyPath)
	credential := readTestListenerCredential(t, ready.CredentialsFile)
	client := http.Client{Timeout: devLWCReadyFileTimeout}
	defer client.CloseIdleConnections()
	get := func(path string) []byte {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, ready.URL+path, nil)
		if err != nil {
			t.Fatal("could not create preview request")
		}
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.SetBasicAuth("glade", credential.Capability)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("preview request failed: %s", path)
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s returned %d: %v", path, resp.StatusCode, err)
		}
		return body
	}

	// The ready file can precede watch setup. Wait for a valid save to be observed.
	metadata := validMetadata
waitForWatcher:
	for {
		metadata += "\n"
		writeTestFile(t, trigger+"-meta.xml", metadata)
		select {
		case line := <-output:
			if !strings.HasPrefix(line, "Reloaded Visualforce") {
				t.Fatalf("valid save output = %q", line)
			}
			break waitForWatcher
		case <-time.After(3 * watch.DefaultDebounce):
		case <-ctx.Done():
			t.Fatal("watcher did not observe a valid save")
		}
	}

	writeTestFile(t, trigger+"-meta.xml", `<ApexTrigger><status>`)
	var line string
	select {
	case line = <-output:
	case <-ctx.Done():
		t.Fatal("watcher did not report the refused save")
	}
	if strings.Contains(line, "Reloaded") || !strings.Contains(line, "reload failed: invalid trigger metadata") {
		t.Errorf("refused save output = %q, want the validation error", line)
	}
	var payload struct{ Runs []server.DevRunEvent }
	if err := json.Unmarshal(get("/lightning/local/runs.json"), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Runs) == 0 {
		t.Fatal("dev run events are missing")
	}
	last := payload.Runs[len(payload.Runs)-1]
	if last.Status != "error" || last.Reload || !strings.Contains(last.Error, "invalid trigger metadata") || last.FinishedAt == "" {
		t.Errorf("refused save result = %+v, want a terminal validation error", last)
	}
	if body := get("/apex/ReloadProbe"); !bytes.Contains(body, []byte("Working preview")) {
		t.Error("the working Visualforce page did not render after the refused save")
	}
}

type devVFReloadOutput chan string

func (w devVFReloadOutput) Write(p []byte) (int, error) {
	w <- string(p)
	return len(p), nil
}

func TestPrintDevVFStartupSummaryListsPagesAndWatchedFiles(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/pages/Core.page"), `<apex:page/>`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/pages/CardHost.page"), `<apex:page/>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	printDevVFStartupSummary(&out, "127.0.0.1:8080", p)

	for _, want := range []string{
		"Visualforce dev server: http://127.0.0.1:8080",
		"Pages:",
		"  /apex/CardHost",
		"  /apex/Core",
		"Watching " + p.Root + " for .page, .component, .cls, aura, lwc, and static resource changes.",
	} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("missing %q in %s", want, out.String())
		}
	}
}

func TestPrintDevVFStartupSummaryBoundsPages(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
	for i := 0; i < 12; i++ {
		name := "Page" + string(rune('A'+i))
		writeTestFile(t, filepath.Join(root, "force-app/main/default/pages", name+".page"), `<apex:page/>`)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	printDevVFStartupSummary(&out, "127.0.0.1:8080", p)

	if !strings.Contains(out.String(), "Pages: 12 available") {
		t.Fatalf("summary did not show page count:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "... 4 pages omitted.") {
		t.Fatalf("summary did not cap pages:\n%s", out.String())
	}
	if strings.Contains(out.String(), "/apex/PageI") {
		t.Fatalf("summary included pages beyond compact startup cap:\n%s", out.String())
	}
}

func TestRunDevVFHelpUsesVisualforceHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(t.Context(), []string{"dev", "vf", "--help"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr=%s", code, stderr.String())
	}
	got := stdout.String()
	for _, want := range []string{
		"Start a local Visualforce preview development server",
		"Preview feature:",
		"glade dev vf [--project <root>] [--port <port>|--addr <host:port>] [--ready-file <path>]",
		"--ready-file /tmp/glade-vf-ready.json",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %s", want, got)
		}
	}
}

func TestWriteDevVFReadyFileWritesURLAddressAndPages(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/pages/Core.page"), `<apex:page/>`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/pages/CardHost.page"), `<apex:page/>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}

	readyPath := filepath.Join(t.TempDir(), "ready.json")
	if err := writeDevVFReadyFile(readyPath, "127.0.0.1:48321", p, ""); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(readyPath)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		URL   string   `json:"url"`
		Addr  string   `json:"addr"`
		Pages []string `json:"pages"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("readiness file is not JSON: %v\n%s", err, data)
	}
	if got.URL != "http://127.0.0.1:48321" {
		t.Fatalf("URL = %q", got.URL)
	}
	if got.Addr != "127.0.0.1:48321" {
		t.Fatalf("addr = %q", got.Addr)
	}
	wantPages := []string{"/apex/CardHost", "/apex/Core"}
	if strings.Join(got.Pages, ",") != strings.Join(wantPages, ",") {
		t.Fatalf("pages = %#v, want %#v", got.Pages, wantPages)
	}
}

func TestApplyDevVFProjectDataFixturesSeedsStorageFixtures(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "data", "accounts.json"), `{
  "version": "glade.storage.v1",
  "objects": [{
    "name": "Account",
    "records": [{
      "id": "001000000000001AAA",
      "fields": {"Name": {"kind": "string", "string": "Acme"}}
    }]
  }]
}`)
	writeTestFile(t, filepath.Join(root, "data", "notes.json"), `{"notes":["not a storage fixture"]}`)
	org := storage.NewOrgState()
	org.Objects["Account"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "Account", KeyPrefix: "001", Fields: map[string]storage.Field{"Name": {APIName: "Name", Type: storage.FieldString}}},
		Records:    map[storage.ID]storage.Record{},
	}

	if err := applyDevVFProjectDataFixtures(root, &org); err != nil {
		t.Fatal(err)
	}

	account := org.Objects["Account"]
	record := account.Records["001000000000001AAA"]
	if record.Fields["Name"].String != "Acme" {
		t.Fatalf("seeded Account = %#v", account.Records)
	}
}

func TestDevProjectDataFixtureUpdatesLaterGeneratedAccount(t *testing.T) {
	for _, loader := range []struct {
		name string
		load func(string, *storage.OrgState) error
	}{
		{"VF", applyDevVFProjectDataFixtures},
		{"LWC", applyDevLWCProjectDataFixtures},
	} {
		for _, layout := range []string{"combined", "split", "retry-only"} {
			t.Run(loader.name+"/"+layout, func(t *testing.T) {
				root := t.TempDir()
				write := func(name, objects string) {
					writeTestFile(t, filepath.Join(root, "data", name+".json"), `{"version":"glade.storage.v1","objects":[`+objects+`]}`)
				}
				write("01-seed", `{"name":"Account","records":[{"id":"001000000000001","fields":{"Name":{"kind":"string","string":"Seed"}}}]}`)
				extra := `{"fields":{"Name":{"kind":"string","string":"Other"}}}`
				target := `{"alias":"target","fields":{"Name":{"kind":"string","string":"Before rename"},"BillingKey__c":{"kind":"string","string":"B-42"}}}`
				switch layout {
				case "split":
					write("02-extra", `{"name":"Account","records":[`+extra+`]}`)
				case "combined":
					target = extra + "," + target
				}
				write("03-generate", `{"name":"Account","records":[`+target+`]},
					{"name":"Contact","records":[{"fieldRefs":{"AccountId":"target"}}]}`)
				write("04-rename", `{"name":"Account","records":[{"id":"001000000000002","fields":{
					"Name":{"kind":"string","string":"After rename"},"BillingKey__c":{"kind":"string","string":"B-42"}
				}}]}`)

				org := storage.NewOrgState()
				org.APIVersion = "67.0"
				storage.EnsureStandardObject(&org, "Account")
				org.Objects["Account"].Definition.Fields["BillingKey__c"] = storage.Field{
					APIName: "BillingKey__c", Type: storage.FieldString, Unique: true,
				}
				if err := loader.load(root, &org); err != nil {
					t.Fatal(err)
				}
				matches := 0
				for _, account := range org.Objects["Account"].Records {
					if account.Fields["BillingKey__c"].String == "B-42" {
						matches++
					}
				}
				query, err := soql.Parse("SELECT AccountId, Account.Name FROM Contact")
				if err != nil {
					t.Fatal(err)
				}
				result, err := soql.Execute(org, query)
				if err != nil {
					t.Fatal(err)
				}
				if len(result.Records) != 1 {
					t.Fatalf("got %d Contacts, want 1", len(result.Records))
				}
				fields := result.Records[0].Fields
				if id, name := fields["AccountId"].ID, fields["Account.Name"].String; matches != 1 || id != "001000000000002" || name != "After rename" {
					t.Fatalf("got %d Accounts with B-42, Contact.AccountId %q, Contact.Account.Name %q", matches, id, name)
				}
			})
		}
	}
}

func TestDevVFRejectsUnsupportedStorageFixtureVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "seed.json")
	writeTestFile(t, path, `{"version":"glade.storage.v0","objects":[]}`)
	_, ok, err := readDevVFProjectDataFixture(path)
	var versionErr storage.UnsupportedFixtureVersionError
	if ok || !errors.As(err, &versionErr) || versionErr.Version != "glade.storage.v0" {
		t.Fatalf("unsupported fixture: matched=%t error=%v", ok, err)
	}
}

func TestApplyDevVFProjectDataFixturesSeedsSFDXTreeData(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "data", "accounts.json"), `[
  {
    "attributes": {"type": "Account", "referenceId": "LocalShellAccount"},
    "Name": "Local Shell Account",
    "Industry": "Technology",
    "Active__c": true
  }
]`)
	org := storage.NewOrgState()
	org.Objects["Account"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "Account", KeyPrefix: "001", Fields: map[string]storage.Field{
			"Name":      {APIName: "Name", Type: storage.FieldString},
			"Industry":  {APIName: "Industry", Type: storage.FieldString},
			"Active__c": {APIName: "Active__c", Type: storage.FieldBoolean},
		}},
		Records: map[storage.ID]storage.Record{},
	}

	if err := applyDevVFProjectDataFixtures(root, &org); err != nil {
		t.Fatal(err)
	}

	account := org.Objects["Account"]
	if len(account.Records) != 1 {
		t.Fatalf("records = %#v", account.Records)
	}
	for _, record := range account.Records {
		if record.Fields["Name"].String != "Local Shell Account" || !record.Fields["Active__c"].Boolean {
			t.Fatalf("record = %#v", record)
		}
	}
}

func TestApplyDevVFProjectDataFixturesSeedsSFDXRecordsObject(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "data", "contacts.json"), `{
  "records": [
    {
      "attributes": {"type": "Contact", "referenceId": "LocalShellContact"},
      "LastName": "Smith",
      "Phone": "415-555-0100"
    }
  ]
}`)
	org := storage.NewOrgState()

	if err := applyDevVFProjectDataFixtures(root, &org); err != nil {
		t.Fatal(err)
	}

	contact := org.Objects["Contact"]
	if contact.Definition.KeyPrefix != "003" {
		t.Fatalf("Contact key prefix = %q", contact.Definition.KeyPrefix)
	}
	if _, ok := contact.Definition.Fields["LastName"]; !ok {
		t.Fatalf("Contact fields = %#v", contact.Definition.Fields)
	}
	if len(contact.Records) != 1 {
		t.Fatalf("Contact records = %#v", contact.Records)
	}
	for _, record := range contact.Records {
		if record.Fields["LastName"].String != "Smith" || record.Fields["Phone"].String != "415-555-0100" {
			t.Fatalf("record = %#v", record)
		}
	}
}

func TestApplyDevVFProjectDataFixturesIgnoresSFDXDataPlanArrays(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "data", "sample-data-plan.json"), `[
  {
    "sobject": "Account",
    "saveRefs": true,
    "resolveRefs": false,
    "files": ["Accounts.json"]
  }
]`)
	writeTestFile(t, filepath.Join(root, "data", "accounts.json"), `[
  {
    "attributes": {"type": "Account", "referenceId": "LocalShellAccount"},
    "Name": "Local Shell Account"
  }
]`)
	org := storage.NewOrgState()
	org.Objects["Account"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "Account", KeyPrefix: "001", Fields: map[string]storage.Field{
			"Name": {APIName: "Name", Type: storage.FieldString},
		}},
		Records: map[storage.ID]storage.Record{},
	}

	if err := applyDevVFProjectDataFixtures(root, &org); err != nil {
		t.Fatal(err)
	}

	account := org.Objects["Account"]
	if len(account.Records) != 1 {
		t.Fatalf("records = %#v", account.Records)
	}
}

func TestApplyDevVFProjectDataFixturesIgnoresUnknownJSONWithBOM(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "data", "export.json"), "\xef\xbb\xbf"+`{
  "records": {},
  "cleaners": [],
  "extId": "External_Id__c",
  "queries": []
}`)
	org := storage.NewOrgState()

	if err := applyDevVFProjectDataFixtures(root, &org); err != nil {
		t.Fatal(err)
	}
}

func TestApplyDevVFProjectDataFixturesSeedsSFDXTreeDataWithBOM(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "data", "accounts.json"), "\xef\xbb\xbf\n"+`[
  {
    "attributes": {"type": "Account", "referenceId": "LocalShellAccount"},
    "Name": "Local Shell Account"
  }
]`)
	org := storage.NewOrgState()
	org.Objects["Account"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "Account", KeyPrefix: "001", Fields: map[string]storage.Field{
			"Name": {APIName: "Name", Type: storage.FieldString},
		}},
		Records: map[storage.ID]storage.Record{},
	}

	if err := applyDevVFProjectDataFixtures(root, &org); err != nil {
		t.Fatal(err)
	}

	account := org.Objects["Account"]
	if len(account.Records) != 1 {
		t.Fatalf("records = %#v", account.Records)
	}
}

func TestNormalizeDevVFServeErrorIgnoresNormalServerClose(t *testing.T) {
	if err := normalizeDevVFServeError(http.ErrServerClosed); err != nil {
		t.Fatalf("ErrServerClosed normalized to %v", err)
	}
	want := errors.New("listen failed")
	if err := normalizeDevVFServeError(want); !errors.Is(err, want) {
		t.Fatalf("unexpected normalized error: %v", err)
	}
}

func TestDevProjectRetriesCompanionDrift(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	class := filepath.Join(root, "force-app/main/default/classes/Factory.cls")
	writeTestFile(t, class, "public class Factory { public Factory() {} }")
	writeAPI := func(api string) {
		writeTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
	}
	for _, second := range []string{"68.0", "67.0"} {
		writeAPI("67.0")
		attempts := 0
		state, err := loadDevProject(root, func(root string) (project.Project, typesys.Index, error) {
			p, index, err := loadProjectIndex(root)
			attempts++
			if attempts == 1 {
				writeAPI("68.0")
			} else {
				writeAPI(second)
			}
			return p, index, err
		})
		if attempts != 2 {
			t.Fatalf("loads = %d, want 2", attempts)
		}
		if second == "67.0" {
			var mismatch *typesys.SourceSnapshotMismatchError
			if !errors.As(err, &mismatch) || state.runtime != nil {
				t.Fatalf("continuous drift: runtime present = %t, error = %v", state.runtime != nil, err)
			}
			continue
		}
		if err != nil || state.runtimeErr != nil || state.runtime == nil {
			t.Fatalf("settled edit: load error = %v, runtime error = %v", err, state.runtimeErr)
		}
		method, found, _ := state.runtime.ResolveVisualforceControllerConstructor("Factory", nil)
		if !found || method.APIVersion != second {
			t.Errorf("reloaded constructor API = %q, want %s", method.APIVersion, second)
		}
	}
}
