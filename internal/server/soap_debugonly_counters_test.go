package server

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

var (
	soapCounterCPU     = regexp.MustCompile(`Maximum CPU time: (\d+) out of`)
	soapCounterHeap    = regexp.MustCompile(`Maximum heap size: (\d+) out of`)
	soapCounterTrigger = regexp.MustCompile(`(?:out|trigger)=(\d+)`)
	soapCounterOuter   = regexp.MustCompile(`(?:CPU|read)=(\d+)`)
)

func soapCounterValues(pattern *regexp.Regexp, log string) []string {
	var values []string
	for _, match := range pattern.FindAllStringSubmatch(log, -1) {
		values = append(values, match[1])
	}
	return values
}

// soapCounterMisread names a scope whose CPU time is not the reading the code
// last took in it. The message holds the readings of the run.
func soapCounterMisread(cpu []string, message string) string {
	if outer := soapCounterOuter.FindAllStringSubmatch(message, -1); outer != nil {
		if last := outer[len(outer)-1][1]; cpu[len(cpu)-1] != last {
			return "outer scope prints " + cpu[len(cpu)-1] + ", last reading " + last
		}
	}
	if inner := soapCounterTrigger.FindStringSubmatch(message); inner != nil && cpu[0] != inner[1] {
		return "trigger scope prints " + cpu[0] + ", last reading " + inner[1]
	}
	return ""
}

// The Debugonly log prints zero heap in every scope. Its CPU time is the last
// reading of Limits.getCpuTime(), zero in a scope that ends before any reading,
// whatever DML, queries and loops ran. The CPU times of two native runs differ,
// so the test compares each scope with the readings of its own run.
//
// gaps.tsv lists what Glade does not do. refresh: Salesforce also refreshes the
// counter by itself in some long runs, Glade prints zero. trace: Glade stops
// recording at 10000 trace events, so the log lacks the trigger scopes that
// follow. A case that starts to match fails the test.
//
// NATIVE soap_debugonly_counters internal/server/testdata/soap_debugonly_counters/org.tsv anonymous 50.0 and 62.0 (plain), 62.0,67.0,68.0 (read)
func TestSOAPApexDebugOnlyScopeCountersMatchNative(t *testing.T) {
	const dir = "testdata/soap_debugonly_counters/"
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(dir + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	type native struct {
		success string
		cpu     [][]string
	}
	rows := map[[2]string]*native{}
	var order [][2]string
	for i, line := range strings.Split(strings.TrimSpace(read("org.tsv")), "\n")[1:] {
		cells := strings.Split(line, "\t")
		if len(cells) != 7 {
			t.Fatalf("org.tsv:%d has %d cells", i+2, len(cells))
		}
		key := [2]string{cells[1], cells[0]}
		if rows[key] == nil {
			rows[key] = &native{success: cells[3]}
			order = append(order, key)
		}
		cpu := strings.Split(cells[4], ",")
		if strings.Trim(cells[5], "0,") != "" {
			t.Errorf("org.tsv:%d: native heap %s", i+2, cells[5])
		}
		if misread := soapCounterMisread(cpu, cells[6]); misread != "" {
			t.Errorf("org.tsv:%d: native %s", i+2, misread)
		}
		rows[key].cpu = append(rows[key].cpu, cpu)
	}
	gaps := map[[2]string]string{}
	for i, line := range strings.Split(strings.TrimSpace(read("gaps.tsv")), "\n")[1:] {
		cells := strings.Split(line, "\t")
		if len(cells) != 3 || cells[2] != "refresh" && cells[2] != "trace" {
			t.Fatalf("invalid gaps.tsv:%d", i+2)
		}
		for _, api := range strings.Fields(cells[1]) {
			gaps[[2]string{api, cells[0]}] = cells[2]
		}
	}
	handlers := map[string]*Server{}
	for _, key := range order {
		api, id := key[0], key[1]
		t.Run(api+"/"+id, func(t *testing.T) {
			kind, _, _ := strings.Cut(id, "_")
			h := handlers[api+kind]
			if h == nil {
				h = soapCounterServer(t, api, map[string]string{
					"classes/R2Work.cls":      read("classes/" + map[string]string{"read": "R2WorkRead", "plain": "R2WorkPlain"}[kind] + ".cls"),
					"classes/R2Queue.cls":     read("classes/R2Queue.cls"),
					"triggers/R2Acct.trigger": read("classes/R2Acct.trigger"),
				})
				handlers[api+kind] = h
			}
			want := rows[key]
			log, result := soapAnonymousDebugResult(t, h, api, "Debugonly", read("cases/"+id+".apex"), want.success)
			cpu := soapCounterValues(soapCounterCPU, log)
			if gaps[key] == "trace" {
				if len(cpu) != 1 {
					t.Errorf("%d scopes, the listed gap has 1", len(cpu))
				}
				return
			}
			if len(cpu) != len(want.cpu[0]) {
				t.Fatalf("%d scopes, native %d", len(cpu), len(want.cpu[0]))
			}
			if heap := soapCounterValues(soapCounterHeap, log); slices.ContainsFunc(heap, func(value string) bool { return value != "0" }) {
				t.Errorf("heap by scope %v, native zero", heap)
			}
			message := result["exceptionMessage"]
			if want.success == "true" {
				message = log
			}
			if misread := soapCounterMisread(cpu, message); misread != "" {
				t.Error(misread)
			}
			for scope := range cpu {
				if soapCounterOuter.MatchString(message) && scope == len(cpu)-1 || scope == 0 && soapCounterTrigger.MatchString(message) {
					continue // Compared with the reading above.
				}
				refreshed := slices.ContainsFunc(want.cpu, func(run []string) bool { return run[scope] != "0" })
				if (cpu[scope] != "0") != refreshed != (gaps[key] == "refresh") {
					t.Errorf("scope %d prints CPU time %s, native %v, listed gap %q", scope, cpu[scope], want.cpu, gaps[key])
				}
			}
		})
	}
	for _, h := range handlers {
		h.Close()
	}
}

func soapCounterServer(t *testing.T, api string, files map[string]string) *Server {
	t.Helper()
	root := t.TempDir()
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	for name, source := range files {
		writeServerTestFile(t, filepath.Join(root, "force-app", name), source)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	s, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	idx := typesys.Build(p, s)
	org := apextest.OrgFromIndex(idx)
	org.APIVersion = api
	h := New(&org)
	h.SetProjectIndex(idx)
	if h.Source, err = NewSourceMetadataFromProject(p); err != nil {
		t.Fatal(err)
	}
	return h
}
