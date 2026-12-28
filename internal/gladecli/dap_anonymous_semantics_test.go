package gladecli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/dap"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestDAPAnonymousNativeAdmission(t *testing.T) {
	for _, tc := range []struct {
		name, api, file, diagnostic string
		database                    bool
	}{
		{
			name: "child-depth", api: "50.0",
			file:       "soql_child_depth_levels/neighbor-g2-36/36-branch.apex",
			diagnostic: "1:22 SOQL statements cannot query aggregate relationships more than 1 level away from the root entity object.",
			database:   true,
		},
		{
			name: "decimal-constructor", api: "62.0",
			file:       "g2p_payment_gate/cases/bare_decimal_rev.apex",
			diagnostic: "Constructor not defined: [commercepayments.AuthorizationReversalRequest].<Constructor>(Decimal, String)",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("../apextest/testdata/conformance", tc.file))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"),
				fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":".","default":true}]}`, tc.api))
			var dbPath string
			if tc.database {
				dbPath = filepath.Join(root, "rejected.sqlite")
			}
			request := dap.LaunchRequest{AnonymousBody: string(data)}
			err = handleDAPLaunch(t.Context(), dap.NewHandler(dap.Snapshot{}), request, root, dbPath, true)
			if err == nil || !strings.HasSuffix(err.Error(), tc.diagnostic) {
				t.Errorf("launch error = %v, want %q", err, tc.diagnostic)
			}
			if tc.database {
				if _, err := os.Stat(dbPath); !os.IsNotExist(err) {
					t.Errorf("stat rejected launch database = %v, want no file", err)
				}
			}
		})
	}
}

func TestDAPAnonymousRejectsMissingSQLiteField(t *testing.T) {
	const family = "../apextest/testdata/conformance/unknown_sobject_field"
	data, err := os.ReadFile(filepath.Join(family, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var sources map[string]string
	if err := json.Unmarshal(data, &sources); err != nil {
		t.Fatal(err)
	}
	source := sources["U_wid_c_ctor"]
	if source == "" {
		t.Fatal("missing captured unknown custom constructor field")
	}
	p, err := project.Load(filepath.Join(family, "project"))
	if err != nil {
		t.Fatal(err)
	}
	org := apextest.OrgFromIndex(buildProjectIndex(p))
	widget := org.Objects["Widget__c"]
	if widget.Definition.APIName != "Widget__c" {
		t.Fatal("missing captured Widget__c schema")
	}
	widget.Definition.CompleteFieldSnapshot = true
	org.Objects["Widget__c"] = widget
	db := filepath.Join(t.TempDir(), "schema.sqlite")
	store, err := storage.OpenSQLite(db)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Save(org); err != nil {
		_ = store.Close()
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	t.Chdir(t.TempDir())
	request := dap.LaunchRequest{AnonymousBody: source}
	err = handleDAPLaunch(t.Context(), dap.NewHandler(dap.Snapshot{}), request, ".", db, true)
	const want = "Field does not exist: NoSuchCustom__c on Widget__c"
	if err == nil || !strings.HasSuffix(err.Error(), want) {
		t.Fatalf("launch error = %v, want %q", err, want)
	}
}

func TestDAPAnonymousAdmitsStoredRecordTypeField(t *testing.T) {
	const family = "../apextest/testdata/conformance/queueable_record_type_access"
	probe, err := os.ReadFile(filepath.Join(family, "omitted-record-type.apex"))
	if err != nil {
		t.Fatal(err)
	}
	captured, err := project.Load(filepath.Join(family, "project"))
	if err != nil {
		t.Fatal(err)
	}
	capturedOrg := apextest.OrgFromIndex(buildProjectIndex(captured))
	const object = "WorkEntry__c"
	field, ok := capturedOrg.Objects[object].Definition.Fields["RecordTypeId"]
	if !ok {
		t.Fatal("missing RecordTypeId from captured WorkEntry schema")
	}
	objectPath := filepath.Join("force-app/main/default/objects", object, object+".object-meta.xml")
	objectMetadata, err := os.ReadFile(filepath.Join(captured.Root, objectPath))
	if err != nil {
		t.Fatal(err)
	}
	for _, api := range []string{"65.0", "66.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"),
				fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Enterprise"}`)
			writeTestFile(t, filepath.Join(root, objectPath), string(objectMetadata))

			// The project declares the object and the saved org supplies its lookup.
			dbPath := filepath.Join(root, "org.sqlite")
			store, org, err := openDBStore(nil, dbPath, root)
			if err != nil {
				t.Fatal(err)
			}
			org.Objects[object].Definition.Fields["RecordTypeId"] = field
			saveErr := store.Save(org)
			closeErr := store.Close()
			if saveErr != nil || closeErr != nil {
				t.Fatalf("save error = %v, close error = %v", saveErr, closeErr)
			}
			request := dap.LaunchRequest{AnonymousBody: string(probe)}
			if err := handleDAPLaunch(t.Context(), dap.NewHandler(dap.Snapshot{}), request, root, dbPath, true); err != nil {
				t.Fatalf("launch rejected captured WorkEntry query: %v", err)
			}
		})
	}
}

func TestDAPAnonymousPrefixInMethod(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":".","default":true}]}`)
	for _, source := range []string{
		"List<Integer> xs = new List<Integer>{1}; ++xs[0];",
		"List<Integer> unused, xs = new List<Integer>{1}; void bump() { ++xs[0]; } bump(); System.assertEquals(2, xs[0]);",
		"void bump(List<Integer> xs) { ++xs[0]; } bump(new List<Integer>{1});",
	} {
		request := dap.LaunchRequest{AnonymousBody: source}
		if err := handleDAPLaunch(t.Context(), dap.NewHandler(dap.Snapshot{}), request, root, "", true); err != nil {
			t.Errorf("%s: %v", source, err)
		}
	}
}
