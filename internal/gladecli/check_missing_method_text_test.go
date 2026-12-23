package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

// TestCheckShowsNativeMissingMethodText compares what glade check prints for
// calls of missing methods with the deployment. A call with the wrong arguments
// keeps the local text, which names the declared parameters.
//
// NATIVE FmRecv testdata/conformance/unknown_methods/org.tsv:2-3060 deploy 50.0-68.0
func TestCheckShowsNativeMissingMethodText(t *testing.T) {
	const missing = "Method does not exist or incorrect signature: "
	fixture := filepath.Join("..", "..", "testdata", "conformance", "unknown_methods")
	sources, err := os.ReadFile(filepath.Join(fixture, "classes.txt"))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	// The receivers Account.SObjectType, Account.fields and an enum constant.
	platform := filepath.Join(deployedComponentsFixture, "missing-method-arguments", "force-app", "main", "default", "classes", "UqnUse.cls")
	platformSource, err := os.ReadFile(platform)
	if err != nil {
		t.Fatal(err)
	}
	platformRows, err := os.ReadFile(filepath.Join(deployedComponentsFixture, "deploy.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			classes := filepath.Join(root, "force-app", "main", "default", "classes")
			if err := os.MkdirAll(classes, 0o700); err != nil {
				t.Fatal(err)
			}
			write := func(path, text string) {
				if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			write(filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			for _, name := range []string{"FmOk", "FmRecv"} {
				_, source, found := strings.Cut(string(sources), " "+name+"\n")
				if !found {
					t.Fatalf("no source of %s", name)
				}
				source, _, _ = strings.Cut(source, "\n=== ")
				// Line 34 is open in TestUnknownMethodsNativeConformance too.
				source = strings.Replace(source, "loc./* c */none();", "", 1)
				write(filepath.Join(classes, name+".cls"), source)
				write(filepath.Join(classes, name+".cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			}
			write(filepath.Join(classes, "UqnUse.cls"), string(platformSource))
			write(filepath.Join(classes, "UqnUse.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			var want, got []string
			for _, line := range strings.Split(string(platformRows), "\n") {
				if f := strings.Split(line, "\t"); len(f) == 8 && f[1] == api && f[3] == "UqnUse" && strings.HasPrefix(f[7], missing+"void none(") {
					want = append(want, f[7])
				}
			}
			for _, line := range strings.Split(string(rows), "\n") {
				if f := strings.Split(line, "\t"); len(f) == 6 && f[0] == api && f[1] == "FmRecv" && f[2] != "34" && strings.HasPrefix(f[5], missing+"void none(") {
					want = append(want, f[5])
				}
			}
			var stdout, stderr bytes.Buffer
			Run(context.Background(), []string{"check", "--project", root, "--json", "--no-cache"}, &stdout, &stderr)
			var report struct {
				Diagnostics []diagnostic.Diagnostic `json:"diagnostics"`
			}
			if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
				t.Fatalf("%v: %s %s", err, &stdout, &stderr)
			}
			for _, d := range report.Diagnostics {
				if d.Code == "GLADESEMA008" || strings.HasPrefix(d.Message, missing+"void none(") {
					got = append(got, d.Message)
				}
			}
			slices.Sort(want)
			slices.Sort(got)
			if len(want) == 0 || !slices.Equal(got, want) {
				t.Errorf("got %d:\n%s\nwant %d:\n%s", len(got), strings.Join(got, "\n"), len(want), strings.Join(want, "\n"))
			}
		})
	}
}
