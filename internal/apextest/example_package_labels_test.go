package apextest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

// The example reads a label of a package, which it declares in glade.yml.
func TestResourcesLabelsExampleDeclaresItsPackage(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "local-tests", "resources-labels")
	for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true}).Suites {
		for _, c := range suite.Cases {
			if c.Problem != nil {
				t.Errorf("%s.%s: %s", c.ClassName, c.Name, c.Problem.Message)
			}
		}
	}
}

// A project that reads a label of a package it does not declare is told two
// ways out. Both give the test the text; project.externalNamespaces does not.
func TestUndeclaredPackageLabelNamesTheWaysOut(t *testing.T) {
	const labels = `<CustomLabels xmlns="http://soap.sforce.com/2006/04/metadata"><labels><fullName>Greeting</fullName><language>en_US</language><protected>false</protected><shortDescription>g</shortDescription><value>Hello</value></labels></CustomLabels>`
	const plain = `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`
	const pkg = `{"namespace":"pkg","packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`
	labelFile := filepath.Join("force-app", "main", "default", "labels", "CustomLabels.labels-meta.xml")
	for _, tc := range []struct{ name, manifest, config, check, want string }{
		{"undeclared", plain, "", `External string does not exist: Greeting. To read a label of package pkg, add the source of the package, or an artifact built from it, to project.managedPackageDependencies in glade.yml. If this project is the package, set "namespace": "pkg" in sfdx-project.json`, "External string does not exist: Greeting"},
		{"source", plain, "project:\n  managedPackageDependencies: [\"pkg:../pkg\"]\n", "", ""},
		{"own namespace", pkg, "", "", ""},
		{"namespace only", plain, "project:\n  externalNamespaces: [pkg]\n", "", `unknown variable "Label.pkg.Greeting"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			root := filepath.Join(dir, "app")
			writeFile(t, filepath.Join(dir, "pkg", "sfdx-project.json"), pkg)
			writeFile(t, filepath.Join(dir, "pkg", labelFile), labels)
			writeFile(t, filepath.Join(root, "sfdx-project.json"), tc.manifest)
			if tc.manifest == pkg {
				writeFile(t, filepath.Join(root, labelFile), labels)
			}
			if tc.config != "" {
				writeFile(t, filepath.Join(root, "glade.yml"), tc.config)
			}
			class := filepath.Join(root, "force-app", "main", "default", "classes", "LabelTest.cls")
			writeFile(t, class, `@IsTest private class LabelTest { @IsTest static void reads() { System.assertEquals('Hello', Label.pkg.Greeting); } }`)
			writeFile(t, class+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`)
			index := loadTestIndex(t, root)
			check := ""
			for _, d := range sema.Analyze(index).Diagnostics {
				check += d.Message
			}
			if check != tc.check {
				t.Errorf("check = %q, want %q", check, tc.check)
			}
			cases := 0
			for _, suite := range Run(index, Options{NoDiskCache: true}).Suites {
				for _, c := range suite.Cases {
					cases++
					got := ""
					if c.Problem != nil {
						got = c.Problem.Message
					}
					if tc.want == "" && got != "" || !strings.Contains(got, tc.want) {
						t.Errorf("message = %q, want %q", got, tc.want)
					}
				}
			}
			if cases != 1 {
				t.Fatalf("%d test results, want 1", cases)
			}
		})
	}
}
