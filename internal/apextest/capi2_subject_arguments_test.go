package apextest

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestCapi2SubjectArgumentFormat(t *testing.T) {
	runCapi2SubjectArguments(t, "capi2_subject_arguments")
}

func runCapi2SubjectArguments(t *testing.T, family string) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family)
	raw, err := os.ReadFile(filepath.Join(dir, "..", "capi2_argument_prefixes", "prefixes.json"))
	if err != nil {
		t.Fatal(err)
	}
	var prefixes []string
	if err := json.Unmarshal(raw, &prefixes); err != nil {
		t.Fatal(err)
	}
	if len(prefixes) == 0 {
		t.Fatal("missing prefix candidates")
	}
	candidates := "'" + strings.Join(prefixes, "','") + "'"
	raw, err = os.ReadFile(filepath.Join(dir, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct{ API, Group, ID, Code string }
	if err = json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := make(map[string]map[string]string)
	s := bufio.NewScanner(f)
	if !s.Scan() || s.Text() != "api\troute\tgroup\tcase\tresult" {
		t.Fatal("invalid native subject header")
	}
	for s.Scan() {
		p := strings.Split(s.Text(), "\t")
		if len(p) != 5 || p[1] != "istest" {
			t.Fatalf("invalid native subject row: %q", s.Text())
		}
		if rows[p[0]] == nil {
			rows[p[0]] = map[string]string{}
		}
		key := p[2] + "/" + p[3]
		if _, ok := rows[p[0]][key]; ok {
			t.Fatalf("API %s duplicate native row %s", p[0], key)
		}
		rows[p[0]][key] = p[4]
	}
	if err := s.Err(); err != nil {
		t.Fatal(err)
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			native := rows[api]
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			classes := map[string]string{}
			// The retained probe bodies are identical across the three original APIs.
			sourceAPI := api
			if major != 67 && major != 68 {
				sourceAPI = "62.0"
			}
			for i, row := range cases {
				if row.API != "" && row.API != sourceAPI {
					continue
				}
				key := row.Group + "/" + row.ID
				if _, ok := native[key]; !ok {
					t.Fatalf("missing row %s", row.ID)
				}
				name := fmt.Sprintf("CapiSubject%04d", i)
				classes[name] = key
				body := strings.ReplaceAll(row.Code, "{{PREFIXES}}", candidates)
				path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
				writeFile(t, path, "@IsTest private class "+name+" { @IsTest static void probe() {\n"+body+"\nSystem.assert(false, 'ROW|'+o); } }")
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			}
			if len(classes) == 0 || len(classes) != len(native) {
				t.Fatalf("probes=%d native=%d", len(classes), len(native))
			}
			run := Run(loadTestIndex(t, root), Options{Parallelism: 1, NoDiskCache: true})
			seen := make(map[string]bool)
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					id, ok := classes[c.ClassName]
					if !ok {
						t.Fatalf("unexpected test class %s", c.ClassName)
					}
					if seen[id] {
						t.Fatalf("duplicate probe %s", id)
					}
					seen[id] = true
					msg := ""
					if c.Problem != nil {
						msg = c.Problem.Message
					}
					_, got, ok := strings.Cut(msg, "ROW|")
					if c.Status != testreport.StatusFail || !ok || strings.TrimSpace(got) != native[id] {
						t.Errorf("%s: native=%s glade=%s %s", id, native[id], c.Status, msg)
					}
				}
			}
			if len(seen) != len(native) {
				t.Errorf("observed=%d native=%d", len(seen), len(native))
			}
		})
	}
}
