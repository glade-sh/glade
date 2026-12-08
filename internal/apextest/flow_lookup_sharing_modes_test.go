package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE Flow lookup without Account CRUD internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/org.tsv:2 @IsTest/runAs 50.0
// NATIVE Flow lookup without Account CRUD internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/org.tsv:3 @IsTest/runAs 51.0
// NATIVE Flow lookup without Account CRUD internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/org.tsv:4 @IsTest/runAs 52.0
// NATIVE Flow lookup without Account CRUD internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/org.tsv:5 @IsTest/runAs 53.0
// NATIVE Flow lookup without Account CRUD internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/org.tsv:6 @IsTest/runAs 54.0
// NATIVE Flow lookup without Account CRUD internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/org.tsv:7 @IsTest/runAs 55.0
// NATIVE Flow lookup without Account CRUD internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/org.tsv:8 @IsTest/runAs 56.0
// NATIVE Flow lookup without Account CRUD internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/org.tsv:9 @IsTest/runAs 57.0
// NATIVE Flow lookup without Account CRUD internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/org.tsv:10 @IsTest/runAs 58.0
// NATIVE Flow lookup without Account CRUD internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/org.tsv:11 @IsTest/runAs 59.0
// NATIVE Flow lookup without Account CRUD internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/org.tsv:12 @IsTest/runAs 60.0
// NATIVE Flow lookup without Account CRUD internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/org.tsv:13 @IsTest/runAs 61.0
// NATIVE Flow lookup without Account CRUD internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/org.tsv:14 @IsTest/runAs 62.0
// NATIVE Flow lookup without Account CRUD internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/org.tsv:15 @IsTest/runAs 63.0
// NATIVE Flow lookup without Account CRUD internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/org.tsv:16 @IsTest/runAs 64.0
// NATIVE Flow lookup without Account CRUD internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/org.tsv:17 @IsTest/runAs 65.0
// NATIVE Flow lookup without Account CRUD internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/org.tsv:18 @IsTest/runAs 66.0
// NATIVE Flow lookup without Account CRUD internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/org.tsv:19 @IsTest/runAs 67.0
// NATIVE Flow lookup without Account CRUD internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/org.tsv:20 @IsTest/runAs 68.0
func TestFlowLookupSharingModesNativeConformance(t *testing.T) {
	runNativeObservationProject(t, "g2p_flow_lookup_sharing_modes", "ModeCheck", []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"}, 1)
}

// NATIVE Flow lookup as owner internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/anonymous/org.tsv:2 anonymous 50.0
// NATIVE Flow lookup as owner internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/anonymous/org.tsv:3 anonymous 51.0
// NATIVE Flow lookup as owner internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/anonymous/org.tsv:4 anonymous 52.0
// NATIVE Flow lookup as owner internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/anonymous/org.tsv:5 anonymous 53.0
// NATIVE Flow lookup as owner internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/anonymous/org.tsv:6 anonymous 54.0
// NATIVE Flow lookup as owner internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/anonymous/org.tsv:7 anonymous 55.0
// NATIVE Flow lookup as owner internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/anonymous/org.tsv:8 anonymous 56.0
// NATIVE Flow lookup as owner internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/anonymous/org.tsv:9 anonymous 57.0
// NATIVE Flow lookup as owner internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/anonymous/org.tsv:10 anonymous 58.0
// NATIVE Flow lookup as owner internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/anonymous/org.tsv:11 anonymous 59.0
// NATIVE Flow lookup as owner internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/anonymous/org.tsv:12 anonymous 60.0
// NATIVE Flow lookup as owner internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/anonymous/org.tsv:13 anonymous 61.0
// NATIVE Flow lookup as owner internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/anonymous/org.tsv:14 anonymous 62.0
// NATIVE Flow lookup as owner internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/anonymous/org.tsv:15 anonymous 63.0
// NATIVE Flow lookup as owner internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/anonymous/org.tsv:16 anonymous 64.0
// NATIVE Flow lookup as owner internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/anonymous/org.tsv:17 anonymous 65.0
// NATIVE Flow lookup as owner internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/anonymous/org.tsv:18 anonymous 66.0
// NATIVE Flow lookup as owner internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/anonymous/org.tsv:19 anonymous 67.0
// NATIVE Flow lookup as owner internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/anonymous/org.tsv:20 anonymous 68.0
// NATIVE private Account lookup internal/apextest/testdata/conformance/g2p_flow_lookup_sharing_modes/anonymous/org.tsv:21 anonymous 67.0
func TestAnonymousFlowLookupSharingNativeConformance(t *testing.T) {
	dir := "testdata/conformance/g2p_flow_lookup_sharing_modes"
	rows, err := os.ReadFile(filepath.Join(dir, "anonymous/org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(dir, "anonymous/probe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	privateBody, err := os.ReadFile(filepath.Join(dir, "anonymous/private.apex"))
	if err != nil {
		t.Fatal(err)
	}
	index := loadTestIndex(t, filepath.Join(dir, "project"))
	for _, row := range strings.Split(strings.TrimSpace(string(rows)), "\n")[1:] {
		col := strings.Split(row, "\t")
		if len(col) != 3 || (col[1] != "anonymous" && col[1] != "anonymous-private") {
			t.Fatal(row)
		}
		name := col[0]
		if col[1] == "anonymous-private" {
			name += "/private"
		}
		t.Run(name, func(t *testing.T) {
			org := orgFromIndexLazy(index)
			org.APIVersion = col[0]
			for i := range org.Metadata.Flows {
				org.Metadata.Flows[i].APIVersion = col[0]
			}
			machine := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true}).newMachine()
			source := string(body)
			if col[1] == "anonymous-private" {
				source = seedAnonymousFlowLookupAccounts(t, machine, string(privateBody))
			}
			program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: col[0]})
			if err != nil {
				t.Fatal(err)
			}
			_, err = machine.Execute(program)
			if err == nil {
				t.Fatal("missing observation")
			}
			var got, want map[string]any
			_, payload, found := strings.Cut(err.Error(), "OBSERVED|")
			if !found || json.NewDecoder(strings.NewReader(payload)).Decode(&got) != nil || json.Unmarshal([]byte(col[2]), &want) != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("native %s, Glade %v", col[2], err)
			}
		})
	}
}

func seedAnonymousFlowLookupAccounts(t *testing.T, machine *vm.VM, source string) string {
	t.Helper()
	org := machine.Org
	const (
		actorID  storage.ID = "005000000000912"
		ownedID  storage.ID = "001000000000910"
		hiddenID storage.ID = "001000000000911"
	)
	var standardProfile storage.ID
	for _, profile := range org.Objects["Profile"].Records {
		if profile.Fields["Name"].String == "Standard User" {
			standardProfile = profile.ID
			break
		}
	}
	if standardProfile == "" {
		t.Fatal("missing Standard User profile")
	}
	actor := storage.Record{ID: actorID, Object: "User", Fields: map[string]storage.Value{
		"ProfileId": storage.IDValue(standardProfile),
	}}
	users := org.Objects["User"]
	users.PutRecord(actor.ID, actor)
	org.Objects["User"] = users
	machine.SetCurrentUser(actor)
	machine.SetToolingExecuteAnonymous(true)

	storage.EnsureStandardObject(org, "Account")
	accounts := org.Objects["Account"]
	for _, target := range []struct {
		id    storage.ID
		owner storage.ID
		name  string
	}{
		{ownedID, actorID, "GladeProbeOwned"},
		{hiddenID, storage.DefaultUserID, "GladeProbeHidden"},
	} {
		accounts.PutRecord(target.id, storage.Record{
			ID: target.id, Object: "Account", System: storage.SystemFields{OwnerID: target.owner},
			Fields: map[string]storage.Value{"Name": storage.StringValue(target.name)},
		})
	}
	org.Objects["Account"] = accounts
	return strings.NewReplacer("OWNED_ACCOUNT_ID", string(ownedID), "HIDDEN_ACCOUNT_ID", string(hiddenID)).Replace(source)
}
