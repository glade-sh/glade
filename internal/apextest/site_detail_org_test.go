package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testreport"
)

func TestSiteDetailOrgFixture(t *testing.T) {
	const fixture = "testdata/site_detail_org"
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), readTestFile(t, filepath.Join(fixture, "sfdx-project.json")))
	for _, dir := range []string{"config", "force-app/main/default/classes"} {
		if err := os.CopyFS(filepath.Join(root, dir), os.DirFS(filepath.Join(fixture, dir))); err != nil {
			t.Fatal(err)
		}
	}
	index := loadTestIndex(t, root)
	for _, method := range []string{"emptySiteOrg", "configuredSiteDetail"} {
		t.Run(method, func(t *testing.T) {
			org, err := orgFromIndexWithError(index)
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := org.Objects["Site"]; !ok {
				t.Fatal("missing Site schema")
			}
			if method == "configuredSiteDetail" {
				fixture, err := storage.ReadFixture(strings.NewReader(readTestFile(t, filepath.Join(fixture, "configured.json"))))
				if err != nil {
					t.Fatal(err)
				}
				if err := storage.ApplyFixture(&org, fixture); err != nil {
					t.Fatal(err)
				}
			}
			opts := Options{SelectedClasses: []string{"RootSiteProbe"}, SelectedMethod: method}
			cases := Discover(index, opts)
			if len(cases) != 1 || !cases[0].SeeAllData {
				t.Fatal("expected one SeeAllData test")
			}
			tc := cases[0]
			methods, compileErrors := compileTestMethodsForIndex(&index, cases)
			programs, invokeErrors := compileTestInvokePrograms(cases)
			key := testCaseKey(tc)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
			result := runCase(t.Context(), tc, methods[key], nil, compileErrors[key], programs[key], invokeErrors[key], runner.base, nil, nil, nil, org, 0, opts, true, nil, nil)
			if result.Status != testreport.StatusPass {
				t.Fatalf("%s: %s, %+v", method, result.Status, result.Problem)
			}
		})
	}
}

func TestSiteDetailProjectMetadata(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("testdata/site_detail_org")); err != nil {
		t.Fatal(err)
	}
	resources := filepath.Join(root, "force-app/main/default/staticresources")
	writeFile(t, filepath.Join(resources, "ReviewBundle.resource-meta.xml"), `<StaticResource><contentType>application/zip</contentType></StaticResource>`)
	writeFile(t, filepath.Join(resources, "ReviewBundle/sample.site-meta.xml"), `<Sample/>`)
	writeFile(t, filepath.Join(resources, "ReviewBundle/sites/sample.site-meta.xml"), `<Sample/>`)
	index := loadTestIndex(t, root)
	for _, method := range []string{"deployedSiteVisible", "configuredSiteDetail"} {
		t.Run(method, func(t *testing.T) {
			run := RunContext(t.Context(), index, Options{
				SelectedClasses: []string{"RootSiteProbe"},
				SelectedMethod:  method,
				NoDiskCache:     true,
				Parallelism:     1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one result for RootSiteProbe.%s, got %+v", method, run.Summary())
			}
			result := run.Suites[0].Cases[0]
			if result.MethodName != method || result.Status != testreport.StatusPass {
				t.Fatalf("%s: %s, %+v", result.MethodName, result.Status, result.Problem)
			}
		})
	}
}
