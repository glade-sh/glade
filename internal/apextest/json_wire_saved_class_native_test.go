package apextest

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexlog"
	"github.com/glade-sh/glade/internal/vm"
)

// The saved-class grid's native debug log encodes pipes as &#124;.
// Account and Contact IDs identify records inserted by each transaction.
// Keep every other byte, including field order and REST URLs.
func TestJSONWireSavedClassNative(t *testing.T) {
	const fixture = "testdata/conformance/surf_json"
	const class = "VersionProbec5f5dc15170c"
	body := readSavedApexFixture(t, filepath.Join(fixture, "jn07.apex"))
	classes := map[string]string{class: "@IsTest private class " + class + " { @IsTest static void probe() {\n" + body + "\n} }"}
	rows := readNativeTSV(t, "testdata/conformance/json_and_exception_transport/org.tsv")
	accountURL := regexp.MustCompile(`/sobjects/Account/(001[[:alnum:]]{15})"`)
	contactURL := regexp.MustCompile(`/sobjects/Contact/(003[[:alnum:]]{15})"`)
	debugRecords := regexp.MustCompile(`(?m)\|USER_DEBUG\|([^\n]*)$`)
	versions := 0
	for _, row := range rows {
		if row["route"] != "istest" || row["probe"] != "jn07" {
			continue
		}
		api := row["api"]
		if api != fmt.Sprintf("%d.0", 50+versions) {
			t.Fatalf("unexpected saved-test API %q", api)
		}
		versions++
		t.Run(api, func(t *testing.T) {
			var want []string
			if err := json.Unmarshal([]byte(row["native_outcome"]), &want); err != nil || len(want) != 6 {
				t.Fatalf("invalid native debug array at %s: %v", api, err)
			}
			messages, problem := runTier2SavedProbe(t, api, classes, class, "probe")
			if problem != nil || len(messages) != len(want) {
				t.Fatalf("native test passed with %d debug lines, got %d and problem %+v", len(want), len(messages), problem)
			}
			parent := accountURL.FindStringSubmatch(messages[3])
			child := contactURL.FindStringSubmatch(messages[3])
			if parent == nil || child == nil {
				t.Fatal("missing queried Account or Contact reference")
			}
			ids := strings.NewReplacer(parent[1], "<account>", child[1], "<contact>")
			normalize := func(line string) string { return strings.ReplaceAll(ids.Replace(line), "&#124;", "|") }
			result := vm.Result{}
			for i, message := range messages {
				if got, native := normalize(message), normalize(want[i]); got != native {
					t.Errorf("campaign debug[%d] = %q, want %q", i, got, native)
				}
				result.DebugEvents = append(result.DebugEvents, vm.DebugEvent{Message: message})
			}
			log := apexlog.Format(&result, nil, apexlog.Options{APIVersion: api, CodeUnit: class + ".probe"})
			records := debugRecords.FindAllStringSubmatch(log, -1)
			if len(records) != len(want) {
				t.Fatalf("got %d USER_DEBUG records, want %d", len(records), len(want))
			}
			for i, record := range records {
				_, payload, ok := strings.Cut(record[1], "|")
				if !ok || ids.Replace(payload) != "DEBUG|"+want[i] {
					t.Errorf("USER_DEBUG[%d] = %q, want DEBUG|%s", i, payload, want[i])
				}
			}
		})
	}
	if versions != 19 {
		t.Fatalf("got %d saved-test versions, want 19", versions)
	}
}
