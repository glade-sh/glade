package gladecli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dap"
)

func TestDAPSavedTestNativeLifecycle(t *testing.T) {
	const api = "62.0"
	var setupArchive struct {
		NativeCases []struct{ ID, Code, Expected string }
	}
	data, err := os.ReadFile("../apextest/testdata/conformance/test_runner.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &setupArchive); err != nil {
		t.Fatal(err)
	}
	var setupBody string
	for _, row := range setupArchive.NativeCases {
		if row.ID == "T001" {
			setupBody = "Object r; " + row.Code + " System.assertEquals('" + row.Expected + "', String.valueOf(r));"
			break
		}
	}
	var connectArchive struct {
		Rows []struct{ API, ID, Code, Native string }
	}
	data, err = os.ReadFile("../apextest/testdata/conformance/connectapi.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &connectArchive); err != nil {
		t.Fatal(err)
	}
	var connectBody string
	for _, row := range connectArchive.Rows {
		if row.API == api && row.ID == "all.ActionLinks.createActionLinkGroupDefinition(String,ConnectApi.ActionLinkGroupDefinitionInput)" {
			connectBody = row.Code + "\nSystem.assertEquals('" + row.Native + "', o);"
			break
		}
	}
	if setupBody == "" || connectBody == "" {
		t.Fatal("missing native setup or isolated ConnectApi case")
	}

	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"),
		`{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	file := filepath.Join(root, "force-app", "main", "default", "classes", "LifecycleProbe.cls")
	writeTestFile(t, file, fmt.Sprintf(`@IsTest
private class LifecycleProbe {
	@TestSetup static void makeData() {
		insert new Account(Name='setup', AccountNumber='A30-setup');
	}
	@IsTest static void setupData() { %s }
	@IsTest static void isolatedDefault() { %s }
	@IsTest(SeeAllData=false) static void isolatedExplicit() { %s }
}`, setupBody, connectBody, connectBody))
	writeTestFile(t, file+"-meta.xml", "<ApexClass><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>")
	const seeAllDataClass = "QueryProbeSeeAllDataTest"
	const seeAllDataSource = "../apextest/testdata/conformance/list_query_see_all_data/project/force-app/main/default/classes/"
	for _, suffix := range []string{".cls", ".cls-meta.xml"} {
		source, err := os.ReadFile(seeAllDataSource + seeAllDataClass + suffix)
		if err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, filepath.Join(filepath.Dir(file), seeAllDataClass+suffix), string(source))
	}
	db := filepath.Join(root, "see-all-data.sqlite")
	if err := runExec(t.Context(), []string{"--project", root, "--db", db,
		"insert new Account(Name='Glade Synthetic Existing Row');"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ class, method, db, want string }{
		{class: "LifecycleProbe", method: "setupData"},
		{class: "LifecycleProbe", method: "isolatedDefault"},
		{class: "LifecycleProbe", method: "isolatedExplicit"},
		{class: seeAllDataClass, method: "seeAllData", db: db, want: `System.AssertException: Assertion Failed: OBSERVED|seeAllData|{"seeAllDataTrueCount":1}`},
	} {
		t.Run(tc.method, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), dapTestTimeout)
			defer cancel()
			handler := dap.NewHandler(dap.Snapshot{})
			request := dap.LaunchRequest{ClassName: tc.class, MethodName: tc.method, Source: tc.method + "();"}
			if err := handleDAPLaunch(ctx, handler, request, root, tc.db, false); err != nil {
				t.Fatal(err)
			}
			handler.Handle(dap.Request{Command: dap.CommandConfigurationDone})
			var stderr strings.Builder
			for {
				select {
				case event := <-handler.Events():
					if event.Event == "terminated" {
						actual := stderr.String()
						if tc.want != "" {
							actual, _, _ = strings.Cut(actual, "\n")
						}
						if actual != tc.want {
							t.Fatalf("saved test output = %q, want %q", stderr.String(), tc.want)
						}
						return
					}
					if event.Event == "output" {
						if output, ok := event.Body.(map[string]any); ok && output["category"] == "stderr" {
							fmt.Fprint(&stderr, output["output"])
						}
					}
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				}
			}
		})
	}
}
