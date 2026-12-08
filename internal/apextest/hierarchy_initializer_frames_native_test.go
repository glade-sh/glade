package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestHierarchyInitializerFramesNative(t *testing.T) {
	const fixture = "testdata/conformance/g2p_hierarchy_initializer_frames"
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	src := filepath.Join(root, "force-app/main/default")
	copyTreePlain(t, filepath.Join(fixture, "objects"), filepath.Join(src, "objects"))
	accepted := make(map[string]bool)
	units := readScopeRunnerTSV(t, filepath.Join(fixture, "units.tsv"), strings.Fields("name saved_api extension template parent_or_nested deploy_error"))
	validationRoot := t.TempDir()
	validationSrc := filepath.Join(validationRoot, "force-app/main/default")
	copyTreePlain(t, filepath.Join(fixture, "objects"), filepath.Join(validationSrc, "objects"))
	for _, u := range units {
		name, api, ext := u[0], u[1], u[2]
		accepted[name] = u[5] == ""
		template, err := os.ReadFile(filepath.Join(fixture, "templates", u[3]+".apex"))
		if err != nil {
			t.Fatal(err)
		}
		body := strings.NewReplacer("SELF", name, "PARENT", u[4]).Replace(string(template))
		kind, sub := "ApexClass", "classes"
		if ext == "trigger" {
			kind, sub = "ApexTrigger", "triggers"
		}
		metadata := fmt.Sprintf(`<%[1]s xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%[2]s</apiVersion><status>Active</status></%[1]s>`, kind, api)
		if accepted[name] {
			path := filepath.Join(src, sub, name+"."+ext)
			writeFile(t, path, body)
			writeFile(t, path+"-meta.xml", metadata)
		}
		major, err := strconv.Atoi(strings.TrimSuffix(api, ".0"))
		if err != nil {
			t.Fatal(err)
		}
		if major < 10 || strings.HasPrefix(name, "FrameBase") {
			path := filepath.Join(validationSrc, sub, name+"."+ext)
			writeFile(t, path, body)
			writeFile(t, path+"-meta.xml", metadata)
		}
	}
	cases := readScopeRunnerTSV(t, filepath.Join(fixture, "cases.tsv"), strings.Fields("ledger case expression unit setup"))
	orgrows := readScopeRunnerTSV(t, filepath.Join(fixture, "org.tsv"), strings.Fields("request_api ledger route case observation"))
	type observation struct{ value, citation string }
	native := make(map[string]observation)
	// Check the compiler at each observed Metadata API. Each declaration
	// carries its own saved API, independent of the transport version.
	deployFindings := make(map[string]string)
	writeFile(t, filepath.Join(validationRoot, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	// Every submitted class and trigger has an explicit saved API sidecar.
	// Share their indexed declarations as the request API changes.
	validateIndex := loadTestIndex(t, validationRoot)
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		validationIndex := validateIndex
		validationIndex.Project.SourceAPIVersion = api
		for _, d := range sema.Analyze(validationIndex).Diagnostics {
			if d.Severity != diagnostic.Error {
				continue
			}
			name := strings.TrimSuffix(filepath.Base(d.File), filepath.Ext(d.File))
			key := api + "/" + name
			// A saved-version rejection occurs before compiling that body.
			if d.Code == "GLADESEMA_VERSION" || deployFindings[key] == "" {
				deployFindings[key] = d.NativeMessage
				if deployFindings[key] == "" {
					deployFindings[key] = d.Message
				}
			}
		}
	}
	replayed := 0
	metadataCells := make(map[string]bool)
	for i, row := range orgrows {
		key := row[0] + "/" + row[3]
		citation := fmt.Sprintf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", row[3], fixture, i+2, row[2], row[0])
		if row[2] == "metadata-deploy" {
			if metadataCells[key] {
				t.Fatal("duplicate metadata row", key)
			}
			metadataCells[key] = true
			got := deployFindings[key]
			if got == "" {
				got = "DEPLOYED"
			}
			if got != row[4] {
				t.Errorf("%s: got %q, want %q", citation, got, row[4])
			}
			replayed++
			continue
		}
		if _, ok := native[key]; ok {
			t.Fatal("duplicate row", key)
		}
		native[key] = observation{row[4], citation}
	}
	index := loadTestIndex(t, root)
	org := orgFromIndex(index)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	triggers, failures := compileProjectTriggers(index)
	if len(failures) > 0 {
		t.Fatal(failures)
	}
	for _, trigger := range triggers {
		if err := runner.base.RegisterTrigger(trigger); err != nil {
			t.Fatal(err)
		}
	}
	groups := make(map[string][][]string)
	for _, c := range cases {
		if accepted[c[3]] {
			groups[c[4]] = append(groups[c[4]], c)
		}
	}
	// The fixed observers contain neither inline SOSL return paths nor
	// SOQL formulas. Their instruction lowering is independent of request API.
	type frameBatch struct {
		setup   string
		cases   [][]string
		program ir.Program
	}
	var compiled []frameBatch
	for _, setup := range []string{"", "triggers", "profile", "user", "org"} {
		cells := groups[setup]
		for len(cells) > 0 {
			batch := cells[:min(len(cells), 100)]
			var script strings.Builder
			switch setup {
			case "profile", "user", "org":
				owner := map[string]string{"profile": "getProfileId", "user": "getUserId", "org": "getOrganizationId"}[setup]
				fmt.Fprintf(&script, "insert new FramePrefs__c(SetupOwnerId=UserInfo.%s(), Value__c='SEED');\n", owner)
			case "triggers":
				var seeds []string
				for _, c := range batch {
					seeds = append(seeds, "new Account(Name='"+c[3]+"')")
				}
				fmt.Fprintf(&script, "List<Account> seeds = new List<Account>{%s}; insert seeds; Map<String,String> descs = new Map<String,String>(); for(Account a : [SELECT Name,Description FROM Account WHERE Id IN :seeds]) descs.put(a.Name,a.Description);\n", strings.Join(seeds, ","))
			}
			for _, c := range batch {
				fmt.Fprintf(&script, "System.debug('OBS|'+(%s));\n", c[2])
			}
			program, err := vm.CompileAnonymous(script.String())
			if err != nil {
				t.Fatal(err)
			}
			compiled = append(compiled, frameBatch{setup, batch, program})
			cells = cells[len(batch):]
		}
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		for version := 1; version < 10; version++ {
			for _, name := range []string{fmt.Sprintf("FrameBody%d", version), fmt.Sprintf("FrameTrigger%d", version), fmt.Sprintf("FrameMaker%ddirect", version)} {
				if !metadataCells[api+"/"+name] {
					t.Fatalf("missing native metadata observation for %s in API %s", name, api)
				}
			}
		}
		for _, group := range compiled {
			batch, setup, program := group.cases, group.setup, group.program
			program.APIVersion = api
			res, err := runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) })
			if err != nil || len(res.Debug) != len(batch) {
				t.Fatalf("API %s setup %q case %s: %d of %d observations, error %v", api, setup, batch[0][1], len(res.Debug), len(batch), err)
			}
			for i, c := range batch {
				obs, ok := native[api+"/"+c[1]]
				if !ok {
					t.Fatalf("missing native row for %s %s", api, c[1])
				}
				if got := res.Debug[i]; got != "OBS|"+obs.value {
					t.Errorf("%s: got %q, want %q", obs.citation, got, obs.value)
				}
				replayed++
			}
		}
	}
	if replayed != len(orgrows) {
		t.Fatalf("replayed %d of %d native rows", replayed, len(orgrows))
	}
}
