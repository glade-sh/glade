package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
)

// ThreatDetectionFeedback.UserId describes as name-pointing in a plain
// Developer org when the whole call chain runs at one source API from 50.0
// to 68.0.
//
// NATIVE name-pointing internal/apextest/testdata/conformance/historical_lookup_debug/threat-feedback-user/org.tsv:2 istest 50-68
func TestThreatFeedbackUserNamePointingTraceNative(t *testing.T) {
	testHistoricalLookupTraces(t, "threat-feedback-user/org.tsv", []string{"ThreatDetectionFeedback_UserId"})
}

const threatFeedbackNamePointingFixture = "testdata/conformance/threat_feedback_user_name_pointing"

// The captured scratch definition: Developer edition, no features.
const threatFeedbackPlainDeveloper = `{"orgName":"glade capture","edition":"Developer","features":[],"settings":{}}`

// NATIVE name-pointing internal/apextest/testdata/conformance/threat_feedback_user_name_pointing/org.tsv:2-20 anonymous 50-68
// NATIVE name-pointing internal/apextest/testdata/conformance/threat_feedback_user_name_pointing/org.tsv:21-39 anonymous 50-68
// NATIVE name-pointing internal/apextest/testdata/conformance/threat_feedback_user_name_pointing/org.tsv:40-58 istest 50-68
func TestThreatFeedbackUserNamePointingRoutesNative(t *testing.T) {
	threatFeedbackNamePointingRows(t, threatFeedbackNamePointingFixture, threatFeedbackPlainDeveloper, 57)
}

const threatFeedbackNamePointingOmittedFixture = "testdata/conformance/threat_feedback_user_name_pointing_omitted"

// The omitted capture's scratch definition: Developer edition, with the
// features and settings keys left out rather than declared empty.
const threatFeedbackPlainDeveloperOmitted = `{"orgName":"glade capture","edition":"Developer"}`

// NATIVE name-pointing internal/apextest/testdata/conformance/threat_feedback_user_name_pointing_omitted/org.tsv:2-6 anonymous 50,56,62,67,68
// NATIVE name-pointing internal/apextest/testdata/conformance/threat_feedback_user_name_pointing_omitted/org.tsv:7-11 istest 50,56,62,67,68
func TestThreatFeedbackUserNamePointingOmittedShapeNative(t *testing.T) {
	threatFeedbackNamePointingRows(t, threatFeedbackNamePointingOmittedFixture, threatFeedbackPlainDeveloperOmitted, 10)
}

// threatFeedbackNamePointingRows replays every row of fixture's org.tsv in
// the captured scratch definition.
func threatFeedbackNamePointingRows(t *testing.T, fixture, scratch string, wantRows int) {
	t.Helper()
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != wantRows {
		t.Fatalf("native rows = %d, want %d", len(rows), wantRows)
	}
	cases := loadedDefaultNativeCases(t, fixture)
	// The parent test owns the indexes so their directories outlive each row.
	indexes := map[string]typesys.Index{}
	for _, row := range rows {
		if _, ok := indexes[row["api"]]; !ok {
			indexes[row["api"]] = threatFeedbackNamePointingIndex(t, fixture, scratch, row["api"])
		}
	}
	for _, row := range rows {
		t.Run(row["id"]+"/"+row["api"], func(t *testing.T) {
			file := cases[row["id"]]
			if file == "" || !strings.EqualFold(row["compiled"], "true") {
				t.Fatalf("unsupported native row: %v", row)
			}
			index := indexes[row["api"]]
			switch row["route"] {
			case "anonymous":
				source, err := os.ReadFile(filepath.Join(fixture, file))
				if err != nil {
					t.Fatal(err)
				}
				got := strings.TrimSpace(strings.TrimPrefix(runAnonymousRouteProbe(t, index, row["api"], string(source)), "Assertion Failed:"))
				if want := nativeOutcome(row["outcome"]); got != want {
					t.Fatalf("Glade=%s\nnative=%s", got, want)
				}
			case "istest":
				want := loadedDefaultMethodOutcomes(t, row["outcome"])
				run := Run(index, Options{SelectedClasses: []string{file}, NoDiskCache: true, Parallelism: 1})
				got := map[string]string{}
				for _, suite := range run.Suites {
					for _, c := range suite.Cases {
						outcome := "Pass"
						if c.Status != testreport.StatusPass || c.Problem != nil {
							outcome = "Fail"
							if c.Problem != nil {
								outcome += " " + c.Problem.Type + ": " + c.Problem.Message
							}
						}
						got[c.MethodName] = outcome
					}
				}
				if len(got) != len(want) {
					t.Errorf("methods: Glade %d, native %d", len(got), len(want))
				}
				for method, native := range want {
					if got[method] != native {
						t.Errorf("%s: Glade=%q native=%q", method, got[method], native)
					}
				}
			default:
				t.Fatalf("unknown route %q", row["route"])
			}
		})
	}
}

// threatFeedbackNamePointingIndex deploys the fixture's classes and triggers
// at api in the captured scratch definition.
func threatFeedbackNamePointingIndex(t *testing.T, fixture, scratch, api string) typesys.Index {
	t.Helper()
	classes := map[string]string{}
	triggers := map[string]string{}
	for folder, into := range map[string]map[string]string{"classes": classes, "triggers": triggers} {
		entries, err := os.ReadDir(filepath.Join(fixture, folder))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			body, err := os.ReadFile(filepath.Join(fixture, folder, entry.Name()))
			if err != nil {
				t.Fatal(err)
			}
			into[strings.TrimSuffix(strings.TrimSuffix(entry.Name(), ".cls"), ".trigger")] = string(body)
		}
	}
	return nativeBoundaryIndexWithClassAPIs(t, api, classes, nil, nil, nativeBoundaryMetadata{
		triggers:          triggers,
		scratchDefinition: scratch,
	})
}

// No row covers a call chain that mixes source APIs, anonymous Apex sent
// below 50.0, an org with features, or a namespaced project (every capture
// ran without a namespace). Those keep the merge-base value, false. The
// uniform cells repeat native rows as controls.
func TestThreatFeedbackUserNamePointingBoundaryPins(t *testing.T) {
	const read = `Schema.getGlobalDescribe().get('threatdetectionfeedback').getDescribe().fields.getMap().get('userid').getDescribe().isNamePointing()`
	classes := map[string]string{
		"NpRelayProbe":  `@IsTest private class NpRelayProbe { @IsTest static void direct() { System.assert(false, 'FLAG ' + NpRelayLeaf.read()); } @IsTest static void relay() { System.assert(false, 'FLAG ' + NpRelayMiddle.read()); } }`,
		"NpRelayMiddle": `public without sharing class NpRelayMiddle { public static Boolean read() { return NpRelayLeaf.read(); } }`,
		"NpRelayLeaf":   `public without sharing class NpRelayLeaf { public static Boolean read() { return ` + read + `; } }`,
	}
	const featureOrg = `{"edition":"Developer","features":["PublicSectorAccess","RecordTypes"]}`
	for _, cell := range []struct {
		name, method, testAPI, middleAPI, leafAPI, scratch, namespace, want string
	}{
		// NATIVE threat_feedback_user_name_pointing/org.tsv:40,58 istest 50,68 (withoutSharingHelper).
		{"uniform-50", "direct", "50.0", "50.0", "50.0", threatFeedbackPlainDeveloper, "", "FLAG true"},
		// Saved at 49.0, they run at 50.0 (docs/RELEASE_POLICY.md).
		{"uniform-49", "direct", "49.0", "49.0", "49.0", threatFeedbackPlainDeveloper, "", "FLAG true"},
		{"uniform-68", "direct", "68.0", "68.0", "68.0", threatFeedbackPlainDeveloper, "", "FLAG true"},
		{"uniform-relay-60", "relay", "60.0", "60.0", "60.0", threatFeedbackPlainDeveloper, "", "FLAG true"},
		// Merge-base pins.
		{"test-68-helper-60", "direct", "68.0", "68.0", "60.0", threatFeedbackPlainDeveloper, "", "FLAG false"},
		{"test-60-helper-68", "direct", "60.0", "60.0", "68.0", threatFeedbackPlainDeveloper, "", "FLAG false"},
		{"relay-68-60-68", "relay", "68.0", "60.0", "68.0", threatFeedbackPlainDeveloper, "", "FLAG false"},
		{"feature-org-68", "direct", "68.0", "68.0", "68.0", featureOrg, "", "FLAG false"},
		{"namespace-68", "direct", "68.0", "68.0", "68.0", threatFeedbackPlainDeveloper, "zqns", "FLAG false"},
		{"namespace-omitted-50", "direct", "50.0", "50.0", "50.0", threatFeedbackPlainDeveloperOmitted, "zqns", "FLAG false"},
	} {
		t.Run(cell.name, func(t *testing.T) {
			index := nativeBoundaryIndexWithClassAPIs(t, cell.testAPI, classes, nil,
				map[string]string{"NpRelayMiddle": cell.middleAPI, "NpRelayLeaf": cell.leafAPI},
				nativeBoundaryMetadata{scratchDefinition: cell.scratch, namespace: cell.namespace})
			got := strings.TrimSpace(strings.TrimPrefix(runIsTestRouteProbe(t, index, "NpRelayProbe", cell.method), "Assertion Failed:"))
			if got != cell.want {
				t.Fatalf("Glade=%s, want %s", got, cell.want)
			}
		})
	}
	const helperBlock = "System.debug('FLAG ' + NpRelayLeaf.read());"
	const directBlock = "System.debug('FLAG ' + " + read + ");"
	for _, cell := range []struct {
		name, anonymousAPI, leafAPI, scratch, namespace, block, want string
	}{
		// One source API throughout: NATIVE threat_feedback_user_name_pointing/org.tsv:20
		// anonymous 68 (read in the block) and org.tsv:58 istest 68 (read in a helper).
		{"anonymous-68", "68.0", "68.0", threatFeedbackPlainDeveloper, "", helperBlock, "FLAG true"},
		// Merge-base pins.
		{"anonymous-68-helper-60", "68.0", "60.0", threatFeedbackPlainDeveloper, "", helperBlock, "FLAG false"},
		{"anonymous-49", "49.0", "49.0", threatFeedbackPlainDeveloper, "", helperBlock, "FLAG false"},
		{"anonymous-feature-org-68", "68.0", "68.0", featureOrg, "", helperBlock, "FLAG false"},
		// The block reads the flag itself: a non-global helper is not visible
		// to anonymous Apex outside its namespace.
		{"anonymous-namespace-68", "68.0", "68.0", threatFeedbackPlainDeveloper, "zqns", directBlock, "FLAG false"},
	} {
		t.Run(cell.name, func(t *testing.T) {
			index := nativeBoundaryIndexWithClassAPIs(t, cell.anonymousAPI, classes, nil,
				map[string]string{"NpRelayMiddle": cell.leafAPI, "NpRelayLeaf": cell.leafAPI},
				nativeBoundaryMetadata{scratchDefinition: cell.scratch, namespace: cell.namespace})
			got := strings.TrimSpace(strings.TrimPrefix(runAnonymousRouteProbe(t, index, cell.anonymousAPI,
				cell.block), "Assertion Failed:"))
			if got != cell.want {
				t.Fatalf("Glade=%s, want %s", got, cell.want)
			}
		})
	}
}
