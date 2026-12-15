package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// NATIVE a Standard User reader of a Private Case with no access gets an explicit
// UserRecordAccess row with HasReadAccess=false, from the Case owner's after-insert
// trigger (zero rule CaseShare rows) and from the test user after save; the
// reader's own Case queries return zero rows and the escalation fields hold.
// testdata/conformance/case_phase/observations.tsv:4-5 istest 62.0 67.0 (org.tsv:5-6 holds the same rows with the helper-shortened message)
//
// The anonymous rows (observations.tsv:2-3) need criteria-based sharing at project load
// and are not replayed here.
func TestCasePhaseNativeConformance(t *testing.T) {
	const base = "testdata/conformance/case_phase"
	rows := readNativeTSV(t, filepath.Join(base, "observations.tsv"))
	apis := []string{"62.0", "67.0"}
	supplemental := make(map[string]string)
	for _, row := range readNativeTSV(t, filepath.Join(base, "org.tsv")) {
		api := row["api"]
		if row["route"] != "istest" || api == "62.0" || api == "67.0" {
			continue
		}
		_, observation, found := strings.Cut(row["outcome"], "Actual: ")
		if _, exists := supplemental[api]; exists || !found || observation == "" || row["compiled"] != "true" || row["success"] != "Failed" {
			t.Fatalf("invalid native named observation at %s", api)
		}
		supplemental[api] = observation
		apis = append(apis, api)
	}
	for _, api := range apis {
		runConformanceAPIVersion(t, api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			copyTree(t, filepath.Join(base, "project", "force-app"), filepath.Join(root, "force-app"), api)
			copyTree(t, filepath.Join(base, "project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"), api)
			class := "CasePhaseTest" + strings.TrimSuffix(api, ".0")
			want := supplemental[api]
			if want != "" {
				path := filepath.Join(root, "force-app/main/default/classes")
				copyTree(t, filepath.Join(base, "project/force-app/main/default/classes/CasePhaseTest67.cls-meta.xml"), filepath.Join(path, class+".cls-meta.xml"), api)
				source, err := os.ReadFile(filepath.Join(path, "CasePhaseTest62.cls"))
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(path, class+".cls"), strings.ReplaceAll(string(source), "CasePhaseTest62", class))
			}
			index := loadTestIndex(t, root)
			for _, row := range rows {
				if row["route"] == "istest" && row["api"] == api {
					want = strings.TrimPrefix(row["observation"], "OBS|")
				}
			}
			if want == "" {
				t.Fatalf("no native row for %s", api)
			}
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("%s: expected one asserted observation: %+v", class, run.Summary())
			}
			_, got, _ := strings.Cut(run.Suites[0].Cases[0].Problem.Message, "Actual: ")
			if got != want {
				t.Errorf("%s: Glade=%q native=%q", class, got, want)
			}
		})
	}
}

// NATIVE verified Private Case sharing at source APIs 50.0–68.0.
// testdata/conformance/case_phase/named_source_versions/org.tsv:2-20 istest
func TestCasePhaseNativeSourceVersions(t *testing.T) {
	const base = "testdata/conformance/case_phase"
	rows := readNativeTSV(t, filepath.Join(base, "named_source_versions", "org.tsv"))
	if len(rows) != 19 {
		t.Fatalf("got %d native rows, want one for each source API 50.0–68.0", len(rows))
	}
	fixture := filepath.Join(base, "project", "force-app")
	classDir := filepath.Join("main", "default", "classes")
	source, err := os.ReadFile(filepath.Join(fixture, classDir, "CasePhaseTest67.cls"))
	if err != nil {
		t.Fatal(err)
	}
	for i, row := range rows {
		api := fmt.Sprintf("%d.0", 50+i)
		class, method, ok := strings.Cut(row["method"], ".")
		if row["api"] != api || row["route"] != "istest" || !ok || class == "" || method != "observe" ||
			row["exception_type"] == "" || row["observation"] == "" {
			t.Fatalf("invalid native Case phase row for API %s: %v", api, row)
		}
		runConformanceAPIVersion(t, api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			forceApp := filepath.Join(root, "force-app")
			copyTree(t, fixture, forceApp, "50.0")
			copyTree(t, filepath.Join(base, "project-scratch-def.json"), filepath.Join(root, "config", "project-scratch-def.json"), api)

			classFile := filepath.Join(forceApp, classDir, class+".cls")
			writeFile(t, classFile, strings.ReplaceAll(string(source), "CasePhaseTest67", class))
			copyTree(t, filepath.Join(fixture, classDir, "CasePhaseTest67.cls-meta.xml"), classFile+"-meta.xml", api)

			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("%s: expected one asserted observation: %+v", class, run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			_, got, _ := strings.Cut(problem.Message, "Actual: ")
			if problem.Type != row["exception_type"] || got != row["observation"] {
				t.Errorf("%s: Glade=%s %q, native=%s %q", class, problem.Type, got, row["exception_type"], row["observation"])
			}
		})
	}
}

// Replay each observed effective model. The deployed Private model alone cannot
// distinguish the archived public result from the settled private result.
func TestCasePhaseEffectiveSharingAtAPI50(t *testing.T) {
	const base = "testdata/conformance/case_phase"
	rows := readNativeTSV(t, filepath.Join(base, "case-approval-test-phase/org.tsv"))
	if len(rows) != 2 {
		t.Fatal("expected both API 50 CasePhaseTest67.observe captures")
	}
	observations := make(map[string]vmCoreNativeObservation, len(rows))
	for _, row := range rows {
		if row["api"] != "50.0" || row["entry"] != "CasePhaseTest67.observe" {
			t.Fatalf("unexpected capture: %v", row)
		}
		var observation []vmCoreNativeObservation
		if err := json.Unmarshal([]byte(row["observation_json"]), &observation); err != nil {
			t.Fatal(err)
		}
		if len(observation) != 1 || observation[0].Method != "observe" {
			t.Fatalf("expected one native observation for observe, got %+v", observation)
		}
		observations[row["id"]] = observation[0]
	}
	public := observations["loose-f029a6241c9cdbf00bdf06e8"]
	private := observations["settled-private-deployment"]
	controls := readNativeTSV(t, filepath.Join(base, "case-approval-test-phase/sharing-controls.tsv"))
	if len(controls) != 2 {
		t.Fatalf("expected two archived native Case sharing controls, got %d", len(controls))
	}
	for _, control := range controls {
		message := "Assertion Failed: Expected: EXPECTED, Actual: " + control["observation"]
		if control["api"] != "50.0" || control["effective_sharing_model"] != "ReadWriteTransfer" || message != public.Message {
			t.Fatalf("unexpected archived native Case sharing control: %v", control)
		}
	}
	const publicSetting = `,"objectSettings":{"case":{"sharingModel":"readWriteTransfer"}}`
	const privateSetting = `,"objectSettings":{"case":{"sharingModel":"private"}}`
	for _, tt := range []struct {
		name, model, scratch, editAt, next string
		want                               vmCoreNativeObservation
	}{
		{"EffectiveReadWriteTransfer", "ReadWriteTransfer", publicSetting, "", "", public},
		{"EffectivePrivate", "Private", privateSetting, "", "", private},
		{"DeclaredPrivate", "Private", "", "", "", private},
		{"PublicEditedAfterSeal", "ReadWriteTransfer", publicSetting, "compile_done", privateSetting, public},
		{"PrivateEditedAfterSeal", "Private", privateSetting, "compile_done", publicSetting, private},
		{"OverrideAddedAfterSeal", "Private", "", "compile_done", publicSetting, private},
		{"ScratchEditedBeforeSeal", "Private", publicSetting, "compile_start", privateSetting, private},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"50.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeScratch := func(setting string) {
				writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":[],"settings":{}`+setting+`}`)
			}
			writeScratch(tt.scratch)
			const meta = "force-app/main/default"
			src, dst := filepath.Join(base, "project", meta), filepath.Join(root, meta)
			for _, dir := range []string{"classes", "groups", "objects", "queues", "sharingRules", "triggers"} {
				copyTreePlain(t, filepath.Join(src, dir), filepath.Join(dst, dir))
			}
			writeFile(t, filepath.Join(dst, "objects/Case/Case.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><externalSharingModel>Private</externalSharingModel><sharingModel>`+tt.model+`</sharingModel></CustomObject>`)
			for _, class := range []string{"CasePhaseCapture", "CasePhaseTest62", "CasePhaseTest67"} {
				writeFile(t, filepath.Join(dst, "classes", class+".cls-meta.xml"), gapClassMeta("50.0"))
			}
			writeFile(t, filepath.Join(dst, "triggers/CasePhaseProbe.trigger-meta.xml"), gapTriggerMeta("50.0"))
			opts := Options{SelectedClasses: []string{"CasePhaseTest67"}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1}
			edited := false
			opts.Progress = func(progress TestProgress) {
				if progress.Event == tt.editAt {
					writeScratch(tt.next)
					edited = true
				}
			}
			run := Run(loadTestIndex(t, root), opts)
			if tt.editAt != "" && !edited {
				t.Fatalf("scratch definition edit at %s did not run", tt.editAt)
			}
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one saved test result, got %+v", run.Summary())
			}
			got := run.Suites[0].Cases[0]
			if got.ClassName != "CasePhaseTest67" || got.MethodName != tt.want.Method || got.Status != tt.want.Status ||
				got.Problem == nil || got.Problem.Type != tt.want.ExceptionType || got.Problem.Message != tt.want.Message {
				t.Fatalf("native %+v, Glade %+v: %+v", tt.want, got, got.Problem)
			}
		})
	}
}
