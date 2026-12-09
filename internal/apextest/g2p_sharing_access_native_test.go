package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
)

func TestG2PSharingAccessNativeConformance(t *testing.T) {
	const base = "testdata/conformance/g2p_sharing_access"
	source, err := os.ReadFile(filepath.Join(base, "G2PSharing.cls"))
	if err != nil {
		t.Fatal(err)
	}
	type observation struct {
		outcome  string
		citation string
	}
	type capture struct {
		model string
		api   string
	}
	groups := map[capture]map[string]observation{}
	rows := readNativeTSV(t, filepath.Join(base, "org.tsv"))
	for i, row := range rows {
		key := capture{row["case_model"], row["api"]}
		method := row["method"]
		if key.model == "" || row["route"] != "istest" || row["outcome"] == "" {
			t.Fatalf("incomplete native row %d", i+2)
		}
		if groups[key] == nil {
			groups[key] = map[string]observation{}
		}
		if _, present := groups[key][method]; present {
			t.Fatalf("duplicate native method in row %d", i+2)
		}
		citation := fmt.Sprintf("NATIVE %s %s internal/apextest/%s/org.tsv:%d istest %s",
			method, row["outcome"], base, i+2, key.api)
		groups[key][method] = observation{row["outcome"], citation}
	}
	for key, methods := range groups {
		t.Run(key.model+"/"+key.api, func(t *testing.T) {
			n, err := strconv.Atoi(strings.TrimSuffix(key.api, ".0"))
			if err != nil || n < 50 || n > 68 {
				t.Fatalf("unexpected API %q", key.api)
			}
			root := t.TempDir()
			class := "G2PSharing" + strconv.Itoa(n)
			writeFile(t, filepath.Join(root, "sfdx-project.json"),
				fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, key.api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"),
				`{"edition":"Developer","features":["Communities","ContactsToMultipleAccounts"],"settings":{"communitiesSettings":{"enableNetworksEnabled":true,"enableOotbProfExtUserOpsEnable":true}}}`)
			md := filepath.Join(root, "force-app/main/default")
			path := filepath.Join(md, "classes", class+".cls")
			writeFile(t, path, strings.Replace(string(source), "class G2PSharing ", "class "+class+" ", 1))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+key.api+"</apiVersion><status>Active</status></ApexClass>")
			for object, model := range map[string]string{"Case": key.model, "Lead": "ReadWriteTransfer"} {
				writeFile(t, filepath.Join(md, "objects", object, object+".object-meta.xml"),
					"<CustomObject><sharingModel>"+model+"</sharingModel></CustomObject>")
			}
			index := loadTestIndex(t, root)
			if want, failed := methods["compile"]; failed {
				if len(methods) != 1 {
					t.Fatalf("conflicting compile and execution results")
				}
				var errors []string
				for _, d := range sema.Analyze(index).Diagnostics {
					if d.Severity == diagnostic.Error {
						message := d.NativeMessage
						if message == "" {
							message = d.Message
						}
						errors = append(errors, message)
					}
				}
				if got := strings.Join(errors, " | "); got != want.outcome {
					t.Errorf("%s: Glade=%q", want.citation, got)
				}
				return
			}
			for _, method := range []string{"namedAccess", "communityCounts", "loginCounts"} {
				if _, ok := methods[method]; !ok {
					t.Fatalf("missing native result for %s", method)
				}
			}
			run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
			if len(methods) != 3 || len(run.Suites) != 1 || len(run.Suites[0].Cases) != 3 {
				t.Fatalf("expected three observations: %+v", run.Summary())
			}
			checked := map[string]bool{}
			for _, c := range run.Suites[0].Cases {
				want, present := methods[c.MethodName]
				if !present || checked[c.MethodName] || c.Problem == nil {
					t.Fatalf("unexpected result for %s: %+v", c.MethodName, c.Problem)
				}
				checked[c.MethodName] = true
				_, got, observed := strings.Cut(c.Problem.Message, "Assertion Failed: G2P|")
				if !observed || got != want.outcome {
					t.Errorf("%s: Glade=%q", want.citation, c.Problem.Message)
				}
			}
		})
	}
	if len(groups) != 38 {
		t.Fatalf("expected two sharing models at 19 APIs, got %d groups", len(groups))
	}
}
