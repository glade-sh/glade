package apextest

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// Match source-declared metadata versions as well as the caller API for
// anonymous Apex. The scratch Network is represented by project metadata.
func TestChatterPostedFeedItemNative(t *testing.T) {
	const family = "testdata/conformance/g2p_chatter_feed_item"
	raw, err := os.ReadFile(family + "/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	methods := []string{"personal", "explicitUser", "onRecord", "onGroup", "community", "mention", "markup", "capability", "serialized", "subtypeFields", "siloed", "constructed"}
	const perAPI = 14
	if len(rows) != 1+19*perAPI || rows[0] != "source_api\troute\tmethod\tobservation" {
		t.Fatal("incomplete native matrix")
	}
	for v := 50; v <= 68; v++ {
		api := fmt.Sprintf("%d.0", v)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(family+"/project")); err != nil {
				t.Fatal(err)
			}
			for _, path := range []string{"sfdx-project.json", "force-app/main/default/classes/G2FeedNamed.cls-meta.xml", "force-app/main/default/classes/G2FeedSaved.cls-meta.xml"} {
				path = filepath.Join(root, path)
				source, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, path, strings.ReplaceAll(string(source), "62.0", api))
			}
			index := loadTestIndex(t, root)
			if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native clauses compiled; local diagnostics %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			run := Run(index, Options{SelectedClasses: []string{"G2FeedNamed"}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != len(methods) {
				t.Fatal("incomplete named run")
			}
			observed := map[string]string{}
			for _, result := range run.Suites[0].Cases {
				if result.Problem == nil || !strings.HasSuffix(result.Problem.Type, "AssertException") {
					t.Fatalf("missing named observation for %s", result.MethodName)
				}
				observed[result.MethodName] = result.Problem.Message
			}
			direct, err := os.ReadFile(filepath.Join(root, "anonymous.apex"))
			if err != nil {
				t.Fatal(err)
			}
			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			for _, call := range []struct{ route, source string }{
				{"execute-anonymous", string(direct)},
				{"saved", "System.assert(false, 'OBSERVED|personal|' + JSON.serialize(G2FeedSaved.observe()));"},
			} {
				program, err := vm.CompileAnonymousWithOptions(call.source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				_, err = runner.execute(program, func(m *vm.VM) { m.SetToolingExecuteAnonymous(true) })
				if err == nil {
					t.Fatalf("missing %s assertion", call.route)
				}
				observed[call.route] = err.Error()
			}
			for n := 0; n < perAPI; n++ {
				offset := 1 + (v-50)*perAPI + n
				cols := strings.SplitN(rows[offset], "\t", 4)
				if len(cols) != 4 || cols[0] != api {
					t.Fatalf("invalid native row %d", offset+1)
				}
				method, route := "personal", "execute-anonymous"
				var message string
				if n < len(methods) {
					method = methods[n]
					route = "named-seealldata"
					if method == "siloed" || method == "constructed" {
						route = "named-siloed"
					}
					message = observed[method]
				} else {
					if n == perAPI-1 {
						route = "saved"
					}
					message = observed[route]
				}
				if cols[1] != route || cols[2] != method {
					t.Fatalf("invalid row %d route or method", offset+1)
				}
				t.Run(route+"_"+method, func(t *testing.T) {
					citation := fmt.Sprintf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", method, family, offset+1, route, api)
					_, body, ok := strings.Cut(message, "OBSERVED|"+method+"|")
					if !ok {
						t.Fatalf("%s: observer did not report a value", citation)
					}
					var got, want map[string]any
					if err := json.NewDecoder(strings.NewReader(body)).Decode(&got); err != nil {
						t.Fatalf("%s: %v", citation, err)
					}
					if err := json.Unmarshal([]byte(cols[3]), &want); err != nil {
						t.Fatal(err)
					}
					if method == "subtypeFields" {
						normalizePostedActor(t, got)
					}
					if !reflect.DeepEqual(got, want) {
						t.Fatalf("%s: got %v; want %v", citation, got, want)
					}
				})
			}
		})
	}
}

// Preserve identity relationships and URL paths. Only the scratch user's
// identifying strings and the two org-specific origins are replaced.
func normalizePostedActor(t *testing.T, result map[string]any) {
	t.Helper()
	actor, ok := result["actor"].(map[string]any)
	if !ok {
		t.Fatal("missing actor")
	}
	id, ok := actor["id"].(string)
	if !ok || !strings.HasPrefix(id, "005") || (len(id) != 15 && len(id) != 18) {
		t.Fatal("invalid actor ID")
	}
	first, last := actor["firstName"], actor["lastName"]
	if actor["name"] != fmt.Sprint(first, " ", last) || actor["displayName"] != actor["name"] {
		t.Fatal("actor name mismatch")
	}
	for _, k := range []string{"firstName", "lastName", "companyName", "communityNickname"} {
		if value, ok := actor[k].(string); !ok || value == "" {
			t.Fatalf("actor lacks %s", k)
		}
		actor[k] = "{" + k + "}"
	}
	actor["name"] = "{firstName} {lastName}"
	actor["displayName"] = actor["name"]
	actor["id"] = "{userId}"
	actor["url"] = strings.ReplaceAll(fmt.Sprint(actor["url"]), id, "{userId}")
	photo, ok := actor["photo"].(map[string]any)
	if !ok || photo["smallPhotoUrl"] != result["photoUrl"] {
		t.Fatal("invalid actor photo")
	}
	photo["url"] = strings.ReplaceAll(fmt.Sprint(photo["url"]), id, "{userId}")
	hosts := map[string]string{}
	for _, role := range []struct {
		origin string
		keys   []string
	}{
		{"emailOrigin", []string{"standardEmailPhotoUrl", "fullEmailPhotoUrl"}},
		{"photoOrigin", []string{"largePhotoUrl", "mediumPhotoUrl", "smallPhotoUrl"}},
	} {
		for _, k := range role.keys {
			value, ok := photo[k].(string)
			parsed, err := url.Parse(value)
			if !ok || err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil {
				t.Fatalf("invalid photo URL field %s", k)
			}
			if host, ok := hosts[role.origin]; ok && host != parsed.Host {
				t.Fatalf("inconsistent %s", role.origin)
			}
			hosts[role.origin] = parsed.Host
			photo[k] = strings.Replace(value, "https://"+parsed.Host, "{"+role.origin+"}", 1)
		}
	}
	if hosts["emailOrigin"] == hosts["photoOrigin"] {
		t.Fatal("expected distinct email and profile photo origins")
	}
	result["photoUrl"] = photo["smallPhotoUrl"]
}
