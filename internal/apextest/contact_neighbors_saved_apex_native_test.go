package apextest

import (
	"encoding/csv"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"text/template"

	"github.com/glade-sh/glade/internal/testreport"
)

const contactNeighborsFamily = "testdata/conformance/g2p_contact_neighbors"

type contactNeighborObservation struct {
	line                       int
	caseID, route, observation string
}

func TestContactNeighborsSavedApexNativeConformance(t *testing.T) {
	const oracle = contactNeighborsFamily + "/org.tsv"
	file, err := os.Open(oracle)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	header, err := reader.Read()
	if err != nil || !slices.Equal(header, []string{"case_id", "api", "route", "observation"}) {
		t.Fatalf("invalid header in %s: %v (%v)", oracle, header, err)
	}

	byPhaseAPI := map[[2]string][]contactNeighborObservation{}
	seen := map[[3]string]bool{}
	for {
		fields, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		line, _ := reader.FieldPos(0)
		id, api, route, observation := fields[0], fields[1], fields[2], fields[3]
		key := [3]string{id, api, route}
		if seen[key] {
			t.Fatalf("%s:%d repeats %v", oracle, line, key)
		}
		seen[key] = true
		phase, name, found := strings.Cut(id, "/")
		major, err := strconv.Atoi(strings.TrimSuffix(api, ".0"))
		if !found || name == "" || !slices.Contains([]string{"omitted", "parent", "private"}, phase) ||
			err != nil || major < 50 || major > 68 || fmt.Sprintf("%d.0", major) != api {
			t.Fatalf("invalid native capture at %s:%d: %s %s %s", oracle, line, id, route, api)
		}
		k := [2]string{phase, api}
		byPhaseAPI[k] = append(byPhaseAPI[k], contactNeighborObservation{line, id, route, observation})
	}
	for _, phase := range []string{"omitted", "parent", "private"} {
		for v := 50; v <= 68; v++ {
			major := strconv.Itoa(v)
			api := major + ".0"
			t.Run(phase+"/"+api, func(t *testing.T) {
				rows := byPhaseAPI[[2]string{phase, api}]
				// Each parent run has seven sharing cases, fourteen route cases,
				// and the owner-transfer test. Explicit user-mode Flow deploys at 68.
				wantRows := map[string]int{"omitted": 1, "parent": 22, "private": 4}[phase]
				if phase == "parent" && major == "68" {
					wantRows++
				}
				if len(rows) != wantRows {
					t.Fatalf("want %d native observations, got %d", wantRows, len(rows))
				}
				classes := map[string]bool{}
				for _, row := range rows {
					class, method, ok := strings.Cut(row.route, ".")
					if !ok || method == "" || strings.Contains(method, ".") || !strings.HasSuffix(class, major) {
						t.Fatalf("%s:%d requires a separate replay for %s %s", oracle, row.line, row.route, api)
					}
					classes[class] = true
				}
				root := contactNeighborProject(t, phase, major, classes)
				opts := Options{
					SelectedClasses: slices.Sorted(maps.Keys(classes)),
					Parallelism:     1, NoDiskCache: true,
				}
				if len(rows) == 1 {
					_, opts.SelectedMethod, _ = strings.Cut(rows[0].route, ".")
				}
				run := Run(loadTestIndex(t, root), opts)
				results := map[string]testreport.Case{}
				for _, suite := range run.Suites {
					for _, result := range suite.Cases {
						route := result.ClassName + "." + result.MethodName
						if _, exists := results[route]; exists {
							t.Fatalf("ambiguous Apex result for %s", route)
						}
						results[route] = result
					}
				}
				for _, row := range rows {
					result, ok := results[row.route]
					citation := fmt.Sprintf("NATIVE %s internal/apextest/%s:%d %s %s", row.caseID, oracle, row.line, row.route, api)
					want := "Assertion Failed: CAP|" + row.observation + "|END"
					if !ok || result.Status != testreport.StatusFail || result.EntryNotRun || result.Problem == nil {
						t.Errorf("%s: expected the selected method's capture assertion, got status %q reason %q problem %#v", citation, result.Status, result.Reason, result.Problem)
						continue
					}
					if !strings.HasSuffix(result.Problem.Type, "AssertException") || result.Problem.Message != want {
						t.Errorf("%s\nwant %q\ngot  %s %q", citation, want, result.Problem.Type, result.Problem.Message)
					}
				}
			})
		}
	}
}

func contactNeighborProject(t *testing.T, phase, major string, classes map[string]bool) string {
	t.Helper()
	root := t.TempDir()
	api := major + ".0"
	writeFile(t, filepath.Join(root, "sfdx-project.json"),
		fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
	dir := filepath.Join(root, "force-app/main/default")
	copyTreePlain(t, filepath.Join(contactNeighborsFamily, "metadata"), dir)
	const xmlns = `xmlns="http://soap.sforce.com/2006/04/metadata"`
	if phase != "omitted" {
		model := "ControlledByParent"
		if phase == "private" {
			model = "Private"
		}
		writeFile(t, filepath.Join(dir, "objects/Contact/Contact.object-meta.xml"),
			fmt.Sprintf("<CustomObject %s><enableFeeds>true</enableFeeds><externalSharingModel>%s</externalSharingModel><sharingModel>%s</sharingModel></CustomObject>", xmlns, model, model))
	}
	writeClass := func(name, version, body string) {
		writeFile(t, filepath.Join(dir, "classes", name+".cls"), body)
		writeFile(t, filepath.Join(dir, "classes", name+".cls-meta.xml"),
			fmt.Sprintf("<ApexClass %s><apiVersion>%s</apiVersion><status>Active</status></ApexClass>", xmlns, version))
	}
	data := struct {
		Major         string
		Flow, Private bool
	}{major, major == "68", phase == "private"}
	render := func(path string) string {
		tmpl, err := template.ParseFiles(path)
		if err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		if err := tmpl.Execute(&b, data); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	if classes["G2States"+major] || classes["G2Routes"+major] {
		writeClass("G2Fixture", "50.0", readTestFile(t, filepath.Join(contactNeighborsFamily, "classes/G2Fixture.cls")))
	}
	classTemplate := func(name string) {
		writeClass(name+major, api, render(filepath.Join(contactNeighborsFamily, "classes", name+".cls.tmpl")))
	}
	for name := range classes {
		switch strings.TrimSuffix(name, major) {
		case "G2BaseC", "G2BaseP":
			base := "testdata/conformance/contact_parent_manual_read"
			service := readTestFile(t, filepath.Join(base, "ProbeVisibility.cls"))
			writeClass("G2Visibility"+major, api, strings.ReplaceAll(service, "ProbeVisibility", "G2Visibility"+major))
			body := render(filepath.Join(base, "ProbeVisibilityTest.cls.tmpl"))
			body = strings.NewReplacer("ProbeVisibilityTest", name, "ProbeVisibility.", "G2Visibility"+major+".").Replace(body)
			writeClass(name, api, body)
		case "G2States":
			classTemplate("G2Core")
			classTemplate("G2States")
		case "G2Routes":
			for _, service := range []string{
				"G2QRows", "G2QInline", "G2QSystem", "G2QUser", "G2QDynamic", "G2QLocator",
				"G2QCount", "G2QGrouped", "G2QChildren", "G2QLookup", "G2QAccess", "G2QFixed",
				"G2ContactContent", "G2ContactController", "G2ContactDuplicate",
			} {
				classTemplate(service)
			}
			if data.Flow {
				classTemplate("G2ContactFlow")
				body := render(filepath.Join(contactNeighborsFamily, "G2_Find_Contact.flow-meta.xml.tmpl"))
				writeFile(t, filepath.Join(dir, "flows", "G2_Find_Contact_"+major+".flow-meta.xml"), body)
			}
			classTemplate("G2Routes")
		default:
			t.Fatalf("unsupported saved test class %s", name)
		}
	}
	return root
}
