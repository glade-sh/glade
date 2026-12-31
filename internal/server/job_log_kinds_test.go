package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

var (
	jobLogThrownLine = regexp.MustCompile(`EXCEPTION_THROWN\|\[\d+\]\|`)
	jobLogCPU        = regexp.MustCompile(` cpu=\d+`)
	jobLogTime       = regexp.MustCompile(`^(Lg(?:One|Two))\d+`)
)

// The ApexLog of each kind of job, and its failure, as Salesforce records them.
//
// NATIVE job_log_kinds internal/server/testdata/job_log_kinds/org.tsv batch,event,future,queueable,scheduled 62.0,68.0
func TestToolingApexLogKindsNativeConformance(t *testing.T) {
	const dir = "testdata/job_log_kinds/"
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(dir + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	// One line for a log: its record and what its body shows.
	line := func(operation, request, application, status, user, unit string, errors, debug []string) string {
		var thrown []string
		for _, e := range errors {
			e = jobLogThrownLine.ReplaceAllString(e, "EXCEPTION_THROWN|")
			if len(thrown) == 0 || thrown[len(thrown)-1] != e || !strings.HasPrefix(e, "EXCEPTION_THROWN") {
				thrown = append(thrown, e)
			}
		}
		for i := range debug {
			debug[i] = jobLogCPU.ReplaceAllString(strings.ReplaceAll(debug[i], "&#124;", "|"), "")
		}
		return strings.Join([]string{jobLogTime.ReplaceAllString(operation, "$1"), request, application, status, user,
			jobLogTime.ReplaceAllString(unit, "$1"), strings.Join(thrown, " ; "), strings.Join(debug, " ; ")}, " / ")
	}
	split := func(cell string) []string {
		if cell == "" {
			return nil
		}
		return strings.Split(cell, " ; ")
	}
	native := map[[3]string][]string{} // case, API, org
	var scheduled [][]string
	for _, row := range strings.Split(strings.TrimSpace(read("org.tsv")), "\n")[1:] {
		cells := strings.Split(row, "\t")
		if len(cells) != 12 {
			t.Fatalf("invalid org.tsv row %q", row)
		}
		// The submitting run's own log is the response's, not a job's.
		if cells[3] == "Api" || cells[0] == "caller_fail" {
			continue
		}
		if strings.HasPrefix(cells[0], "scheduled") {
			scheduled = append(scheduled, cells)
			continue
		}
		units := split(cells[9])
		unit := strings.TrimPrefix(strings.TrimPrefix(units[len(units)-1], "[EXTERNAL]|"), "ID|")
		key := [3]string{cells[0], cells[1], cells[2]}
		native[key] = append(native[key], line(cells[3], cells[4], cells[7], cells[6], cells[8], unit, split(cells[10]), split(cells[11])))
	}
	for _, rows := range scheduled {
		job := vm.JobLog{Kind: "ScheduledApex", Name: strings.TrimPrefix(strings.TrimPrefix(split(rows[9])[0], "[EXTERNAL]|"), "ID|")}
		if rows[6] != "Success" {
			job.Err = &vm.RuntimeError{Type: "System.MathException", Message: "Divide by 0"}
		}
		operation, request, application, status := jobLogFields(job)
		if got, want := []string{operation, request, application, status}, []string{rows[3], rows[4], rows[7], rows[6]}; !slices.Equal(got, want) {
			t.Errorf("%s %s: fields %q, native %q", rows[0], rows[1], got, want)
		}
	}
	files := func(api string) map[string]string {
		meta := func(kind string) string {
			return "<" + kind + ` xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion><status>Active</status></` + kind + ">"
		}
		out := map[string]string{
			"main/default/objects/LgEvt__e/LgEvt__e.object-meta.xml":      `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><eventType>HighVolume</eventType><label>LgEvt</label><pluralLabel>LgEvts</pluralLabel><publishBehavior>PublishAfterCommit</publishBehavior></CustomObject>`,
			"main/default/objects/LgEvt__e/fields/Kind__c.field-meta.xml": `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Kind__c</fullName><label>Kind</label><length>80</length><type>Text</type></CustomField>`,
			"main/default/triggers/LgEvtRun.trigger":                      read("classes/LgEvtRun.trigger"),
			"main/default/triggers/LgEvtRun.trigger-meta.xml":             meta("ApexTrigger"),
		}
		for _, name := range []string{"LgBatch", "LgException", "LgFinal", "LgFuture", "LgGood", "LgQueue", "LgSched"} {
			out["classes/"+name+".cls"] = read("classes/" + name + ".cls")
			out["classes/"+name+".cls-meta.xml"] = meta("ApexClass")
		}
		return out
	}
	const automated = "005000000000998"
	servers := map[string]*Server{}
	defer func() {
		for _, h := range servers {
			h.Close()
		}
	}()
	var keys [][3]string
	for key := range native {
		keys = append(keys, key)
	}
	slices.SortFunc(keys, func(a, b [3]string) int { return slices.Compare(a[:], b[:]) })
	for _, key := range keys {
		name, api := key[0], key[1]
		t.Run(api+"/"+key[2]+"/"+name, func(t *testing.T) {
			h := servers[api]
			if h == nil {
				h = soapCounterServer(t, api, files(api))
				h.LimitMode = vm.LimitModeStrict
				h.Org.Objects["User"].Records[automated] = storage.Record{ID: automated, Object: "User", Fields: map[string]storage.Value{"Username": storage.StringValue("autoproc@example.invalid"), "Name": storage.StringValue(storage.AutomatedProcessName), "UserType": storage.StringValue("AutomatedProcess"), "IsActive": storage.BooleanValue(true)}}
				servers[api] = h
			}
			h.apexLogs = apexLogStore{}
			soapAnonymousDebugResult(t, h, api, "Debugonly", read("cases/"+name+".apex"), "true")
			query := "SELECT Id, LogUser.Name, Operation, Request, Application, Status FROM ApexLog ORDER BY Id"
			records, bodies := apexLogsFor(t, h, api, query)
			var got []string
			for i, record := range records {
				text := func(field string) string { value, _ := record[field].(string); return value }
				user := "admin"
				if owner, ok := record["LogUser"].(map[string]any); ok && owner["Name"] == storage.AutomatedProcessName {
					user = "automated"
				}
				var unit string
				var errors, debug []string
				for _, l := range strings.Split(bodies[i], "\n") {
					_, event, _ := strings.Cut(l, "|")
					switch {
					case strings.HasPrefix(event, "CODE_UNIT_STARTED|[EXTERNAL]|"):
						if unit != "" {
							t.Errorf("a second code unit %q in a log of %q", event, unit)
						}
						unit = strings.TrimPrefix(event, "CODE_UNIT_STARTED|[EXTERNAL]|")
					case strings.HasPrefix(event, "EXCEPTION_THROWN|"), strings.HasPrefix(event, "FATAL_ERROR|"):
						errors = append(errors, strings.ReplaceAll(event, "&#124;", "|"))
					case strings.HasPrefix(event, "USER_DEBUG|"):
						_, message, _ := strings.Cut(event, "|DEBUG|")
						debug = append(debug, message)
					}
				}
				got = append(got, line(text("Operation"), text("Request"), text("Application"), text("Status"), user, unit, errors, debug))
				// Only a Queueable's log and a Finalizer's lack the limits.
				limits := strings.Contains(bodies[i], "|CUMULATIVE_LIMIT_USAGE_END")
				queueable := text("Operation") == "QueueableHandler" || text("Operation") == "N/A"
				if limits == queueable {
					t.Errorf("%s: limit block %v", text("Operation"), limits)
				}
				if text("Operation") == "Batch Apex" {
					for _, want := range []string{"SOQL queries: 0 out of 200", "CPU time: ", " out of 60000", "heap size: 0 out of 25000000", "callouts: 0 out of 0", "future calls: 0 out of 0", "added to the queue: 0 out of 1"} {
						if !strings.Contains(bodies[i], want) {
							t.Errorf("batch log lacks %q:\n%s", want, bodies[i])
						}
					}
				}
			}
			want := slices.Clone(native[key])
			slices.Sort(want)
			slices.Sort(got)
			if !slices.Equal(got, want) {
				t.Errorf("Glade:\n  %s\nSalesforce:\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
			}
		})
	}
}

// apexLogsFor returns what a query of ApexLog lists, with each body.
func apexLogsFor(t *testing.T, h *Server, api, query string) (records []map[string]any, bodies []string) {
	t.Helper()
	base := "/services/data/v" + api + "/tooling/"
	var out struct{ Records []map[string]any }
	if err := json.Unmarshal([]byte(serverGet(t, h, base+"query?q="+url.QueryEscape(query), http.StatusOK)), &out); err != nil {
		t.Fatal(err)
	}
	for _, record := range out.Records {
		bodies = append(bodies, serverGet(t, h, base+"sobjects/ApexLog/"+record["Id"].(string)+"/Body", http.StatusOK))
	}
	return out.Records, bodies
}

func serverGet(t *testing.T, h *Server, path string, status int) string {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != status {
		t.Fatalf("GET %s = %d %s", path, rec.Code, rec.Body.String())
	}
	return rec.Body.String()
}
