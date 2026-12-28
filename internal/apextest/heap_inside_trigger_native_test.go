package apextest

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Inside a trigger Limits.getHeapSize() counts what the trigger holds. A list
// that waits in a local of the caller is not in it; one that a static holds is.
// The charge for the trigger context follows the size of this call.
func TestHeapInsideTriggerNativeConformance(t *testing.T) {
	compareSaveAnswers(t, "heap_inside_trigger")
}

func TestTriggerHeapCallsWritesNativeConformance(t *testing.T) {
	compareTriggerHeapRuns(t, "trigger_heap_calls_writes")
}

func TestTriggerHeapContextsNativeConformance(t *testing.T) {
	compareTriggerHeapRuns(t, "trigger_heap_contexts")
}

func TestMixedVersionTriggerHeapNativeConformance(t *testing.T) {
	compareTriggerHeapRuns(t, "mixed_version_trigger_heap")
}

// The capture includes the tests, helper, recorder and trigger. The Tooling
// POST body is absent. This test double performs the insert and four reads
// described in RUN-FACTS using the arguments passed by the saved test.
const triggerHeapCallable = `public class %s implements Callable {
    public Object call(String action, Map<String,Object> args) {
        Integer start = Limits.getHeapSize();
        List<Account> rows = HitRows.make((Integer)args.get('n'), (String)args.get('text'));
        HitSeen.startHeap = start;
        HitSeen.kind = 'mixed';
        HitSeen.active = true;
        HitSeen.beforeSave = Limits.getHeapSize();
        insert rows;
        return HitSeen.report(Limits.getHeapSize());
    }
}`

// class_api belongs to the saved test. Read the installed caller's API
// from the query result, never from the name requested by the driver.
func triggerHeapPhases(t *testing.T, name string, rows [][]string) map[string]*savePhase {
	t.Helper()
	phases := map[string]*savePhase{}
	verified := map[string]string{}
	for _, row := range rows {
		api := row[1]
		phase := phases[api]
		if phase == nil {
			phase = &savePhase{tests: map[string]string{}, triggerAPI: row[7], classes: map[string]saveInstalledClass{}}
			phases[api] = phase
		}
		if phase.triggerAPI != row[7] {
			t.Fatalf("%s: conflicting trigger versions at %s", name, api)
		}
		if row[2] == "istest" {
			class, _, _ := strings.Cut(row[0], ".")
			if old := phase.tests[class]; old != "" && old != row[6] {
				t.Fatalf("%s: conflicting versions for %s at %s", name, class, api)
			}
			phase.tests[class] = row[6]
		}
		if row[2] != "tooling" || !strings.HasPrefix(row[0], "verify") {
			continue
		}
		var result struct {
			EntityTypeName string
			Records        []struct {
				Name       string
				APIVersion float64 `json:"ApiVersion"`
			}
		}
		status, body, _ := strings.Cut(deployCellText.Replace(row[5]), "\n")
		if status != "HTTP 200" || json.Unmarshal([]byte(body), &result) != nil || len(result.Records) != 1 {
			t.Fatalf("%s: invalid Tooling readback %s", name, row[0])
		}
		record := result.Records[0]
		if record.Name == "" || record.APIVersion == 0 {
			t.Fatalf("%s: incomplete Tooling readback %s", name, row[0])
		}
		version := fmt.Sprintf("%.1f", record.APIVersion)
		switch result.EntityTypeName {
		case "ApexClass":
			phase.classes[record.Name] = saveInstalledClass{fmt.Sprintf(triggerHeapCallable, record.Name), version}
		case "ApexTrigger":
			verified[api] = version
		}
	}
	if name == "mixed_version_trigger_heap" {
		for api, phase := range phases {
			if verified[api] != phase.triggerAPI || len(phase.classes) == 0 || len(phase.tests) == 0 {
				t.Fatalf("missing caller or trigger readback at %s", api)
			}
			for _, caller := range phase.classes {
				if caller.api == phase.triggerAPI {
					t.Fatalf("caller and trigger both at %s", caller.api)
				}
				if verified[caller.api] != caller.api {
					t.Fatalf("missing reverse phase for caller at %s", caller.api)
				}
			}
		}
	}
	return phases
}

func compareTriggerHeapRuns(t *testing.T, name string) {
	t.Helper()
	rows := readReleaseGateTSV(t, filepath.Join("testdata", "conformance", name, "org.tsv"),
		"id,api,route,compiled,success,outcome,class_api,trigger_api,residue,run")
	var replay [][]string
	limit := regexp.MustCompile(`^System\.LimitException: Apex heap size too large: [0-9]+$`)
	// RUN-FACTS redacts the Id in the overlength-field refusal.
	recordID := regexp.MustCompile(` with id [A-Za-z0-9]{15}(?:[A-Za-z0-9]{3})?; first error: `)
	// An absolute throw size varies with transaction startup. Keep the
	// exception and check its numeric diagnostic. For the one split control
	// (insertbaseline200own), accept either recorded outcome only.
	alternate := map[[2]string]string{}
	if len(rows)%2 != 0 {
		t.Fatal("missing second capture")
	}
	for i := 0; i < len(rows); i += 2 {
		row, other := rows[i], rows[i+1]
		if row[9] != "one" || other[9] != "two" || !slices.Equal(row[:5], other[:5]) || !slices.Equal(row[6:9], other[6:9]) {
			t.Fatalf("independent captures disagree at %s/org.tsv:%d", name, i+2)
		}
		if row[5] != other[5] {
			if !limit.MatchString(other[5]) || !(limit.MatchString(row[5]) || strings.HasPrefix(row[5], "System.AssertException: Assertion Failed: H|")) {
				t.Fatalf("unexpected disagreement at %s/org.tsv:%d", name, i+2)
			}
			if limit.MatchString(row[5]) {
				row[5] = "System.LimitException: Apex heap size too large"
			}
			alternate[[2]string{row[1], row[0]}] = row[5]
		}
		if row[2] == "tooling" {
			continue
		}
		if row[2] == "anonymous" && row[4] == "True" && row[5] == "ok" {
			row[5] = "" // saveAnonymousAnswer returns an empty outcome on success.
		}
		replay = append(replay, row)
	}
	compareSaveRows(t, name, replay, saveReplay{phases: triggerHeapPhases(t, name, rows), normalize: func(api, id, outcome string) string {
		if want, ok := alternate[[2]string{api, id}]; ok && limit.MatchString(outcome) {
			return want
		}
		return recordID.ReplaceAllString(outcome, " with id <record-id>; first error: ")
	}})
}
