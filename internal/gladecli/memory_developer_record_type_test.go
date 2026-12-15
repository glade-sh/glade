package gladecli

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestMemoryOnlyDeveloperAccountRecordType(t *testing.T) {
	const fixture = "testdata/conformance/developer-account-record-type"
	source, err := os.ReadFile(filepath.Join(fixture, "probe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	rows := readDeveloperNativeObservations(t, fixture)
	for _, api := range []string{"50.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			want := rows[api]["account"]
			if len(want) != 4 {
				t.Fatalf("incomplete native Account observation: %v", want)
			}
			testMemoryOnlyDeveloperAccountRecordType(t, api, string(source), want)
		})
	}
}

func testMemoryOnlyDeveloperAccountRecordType(t *testing.T, api, probe string, want map[string]any) {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	writeTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	const recordType = "force-app/main/default/objects/Account/recordTypes/LgAcct.recordType-meta.xml"
	source, err := os.ReadFile(filepath.Join("../apextest/testdata/conformance/record_type_shape/phases/account_rt", recordType))
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, recordType), string(source))
	program, err := vm.CompileAnonymousWithOptions(probe, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	for _, route := range []struct {
		name string
		load func(string) (storage.OrgState, error)
	}{
		{"server", orgForProject},
		{"DAP", func(root string) (storage.OrgState, error) {
			org, _, _, err := loadDAPStartupState(root)
			return org, err
		}},
	} {
		t.Run(route.name, func(t *testing.T) {
			org, err := route.load(root)
			if err != nil {
				t.Fatal(err)
			}
			definition := org.Objects["Account"].Definition
			found := false
			for _, recordType := range definition.RecordTypes {
				if recordType.DeveloperName == "LgAcct" {
					found = true
					if !recordType.Unavailable {
						t.Error("deployed Account record type is available without a profile grant")
					}
				}
			}
			if !found {
				t.Fatal("deployed Account record type is missing")
			}
			machine := vm.New(nil)
			machine.SetOrg(&org)
			machine.SetToolingExecuteAnonymous(true)
			_, err = machine.Execute(program)
			var failure *vm.RuntimeError
			if !errors.As(err, &failure) || !strings.HasSuffix(failure.Type, "AssertException") {
				t.Fatalf("missing anonymous observation: %v", err)
			}
			_, payload, ok := strings.Cut(failure.ExceptionMessage(), "PROBE_RESULT|")
			var got map[string]any
			if !ok || json.Unmarshal([]byte(payload), &got) != nil {
				t.Fatalf("invalid anonymous observation: %s", failure.ExceptionMessage())
			}
			if !maps.Equal(got, want) {
				t.Errorf("Account observation = %v, want %v", got, want)
			}
		})
	}
}
