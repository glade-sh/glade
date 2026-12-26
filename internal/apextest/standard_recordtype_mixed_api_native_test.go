package apextest

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const recordTypeMixedAPIFixture = "testdata/conformance/standard_recordtype_mixed_api"

// recordTypeMixedAPIProject is the standard_recordtype_routes project
// (record type RT, RTP not assigned, the RtDev__c formula field) at the
// anonymous API, plus RtMix49 (49.0) and RtMix68 (68.0) at their own versions.
func recordTypeMixedAPIProject(t *testing.T, api string) string {
	t.Helper()
	root := recordTypeRouteProject(t, api)
	source := filepath.Join(recordTypeMixedAPIFixture, "project")
	err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		name, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		writeFile(t, filepath.Join(root, name), string(body))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// NATIVE rows: testdata/conformance/standard_recordtype_mixed_api/org.tsv,
// routes anonymous and istest, Developer scratch with PublicSectorAccess and
// RecordTypes, no profile deployed, RTP not assigned. The entry code and the
// classes it calls run at different API versions (RtMix49, RtQ49, RtStkTest49
// and RtStkAsyncTest49 are 49.0; RtMix68, RtW68 and RtQTest68 are 68.0).
//   - NATIVE bla_mixver_desc_68first org.tsv:2 anonymous 68.0 and
//     NATIVE bla_mixver_desc_49first org.tsv:3 anonymous 68.0:
//     RecordTypeInfo.isAvailable() is false in both classes, in either order.
//   - NATIVE bla_mixver_nort org.tsv:4 anonymous 49.0 (calling the 68.0
//     class): an omitted RecordTypeId keeps Master, so the required Category
//     fails.
//   - NATIVE bla_nullrt_formula org.tsv:5 anonymous 68.0: an explicit null
//     RecordTypeId stays null. The RtDev__c read fails natively with "No such
//     column" (field-level security on a field nothing grants), which Glade
//     does not model here; the read is masked.
//   - NATIVE bla_mixapi_cls68_rt_anon49 org.tsv:6 anonymous 49.0 and
//     NATIVE bla_mixapi_cls68_upd_anon49 org.tsv:8 anonymous 49.0: the 68.0
//     class inserts with RecordTypeId=RT (Category gets RT's default) and
//     updates to RT. The explicit check needs the whole chain at 50.0-68.0.
//   - NATIVE bla_mixapi_desc_anon49 org.tsv:7 anonymous 49.0: after the 68.0
//     class describes RT as unavailable, the 49.0 class called next from 49.0
//     code sees it unavailable too (the describe holds for the transaction).
//   - NATIVE bla_async_q49_from_t68 org.tsv:9 istest 68.0: a 49.0 Queueable
//     run by Test.stopTest() in the 68.0 test sees RT unavailable (Passed).
//   - NATIVE bla_sticky_desc_istest49 org.tsv:10 istest 49.0: in a 49.0 test
//     method, after the 68.0 class describes RT as unavailable, the 49.0 class
//     sees it unavailable too (Passed, 't avail=false|false').
//   - NATIVE bla_sticky_desc_async_q49_from_t49 org.tsv:11 istest 49.0: after
//     the 68.0 class describes RT in a 49.0 test, the 49.0 Queueable run by
//     Test.stopTest() sees RT unavailable (Passed, 'false|q avail=false').
func TestStandardRecordTypeMixedAPINativeConformance(t *testing.T) {
	const dir = recordTypeMixedAPIFixture + "/"
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	casesData, err := os.ReadFile(filepath.Join(dir, "cases.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, row := range strings.Split(strings.TrimSpace(string(casesData)), "\n")[1:] {
		cols := strings.Split(row, "\t")
		files[cols[0]] = cols[2]
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines)-1 != len(files) || len(files) != 10 {
		t.Fatalf("native rows = %d, cases = %d, want 10 each", len(lines)-1, len(files))
	}
	masked := 0
	for n, row := range lines[1:] {
		cols := strings.Split(row, "\t")
		if len(cols) != 9 || files[cols[0]] == "" {
			t.Fatalf("invalid native row org.tsv:%d: %s", n+2, row)
		}
		id, api, route := cols[0], cols[1], cols[2]
		citation := fmt.Sprintf("NATIVE %s %sorg.tsv:%d %s %s", id, dir, n+2, route, api)
		if route == "istest" {
			if cols[4] != "Passed" || api != cols[6] {
				t.Fatalf("invalid istest row org.tsv:%d: %s", n+2, row)
			}
			class := files[id]
			t.Run(id, func(t *testing.T) {
				index := loadTestIndex(t, recordTypeMixedAPIProject(t, api))
				run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
				if run.Summary().Total != 1 || len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("%s: unexpected test selection: %+v", citation, run.Summary())
				}
				if problem := run.Suites[0].Cases[0].Problem; problem != nil {
					t.Errorf("%s: native Passed, Glade failed: %s", citation, problem.Message)
				}
			})
			continue
		}
		if route != "anonymous" {
			t.Fatalf("invalid route org.tsv:%d: %s", n+2, row)
		}
		source, err := os.ReadFile(filepath.Join(dir, files[id]))
		if err != nil {
			t.Fatal(err)
		}
		want := scrubRecordTypeRouteOutcome(nativeOutcome(cols[5]))
		t.Run(id, func(t *testing.T) {
			got := scrubRecordTypeRouteOutcome(runAnonymousRouteProbe(t, loadTestIndex(t, recordTypeMixedAPIProject(t, api)), api, string(source)))
			if w, g, ok := maskRecordTypeRouteFormulaFLS(want, got); ok {
				masked++
				want, got = w, g
			}
			if got != want {
				t.Errorf("%s:\nwant %q\nGlade %q", citation, want, got)
			}
		})
	}
	if masked != 1 {
		t.Errorf("RtDev__c reads masked = %d, want 1 (bla_nullrt_formula)", masked)
	}
}

// Boundary: a chain entirely below 50.0 is not captured. The 49.0 class runs at
// 50.0 (docs/RELEASE_POLICY.md), so anonymous 49.0 calling it sees what it sees
// from the captured 68.0 class: RT is unavailable and gives no Category default
// when RecordTypeId is omitted. An explicit
// null RecordTypeId keeps the merge-base INVALID_CROSS_REFERENCE_KEY (the
// pre-existing explicit-null record type rule, unchanged by this behavior).
// The nearest NATIVE row is bla_mixver_nort
// standard_recordtype_mixed_api/org.tsv:4 anonymous 49.0, where the called
// class is 68.0.
func TestStandardRecordTypeMixedAPIBoundaryAll49(t *testing.T) {
	const api = "49.0"
	index := loadTestIndex(t, recordTypeMixedAPIProject(t, api))
	for source, want := range map[string]string{
		"System.debug('OBS avail=' + RtMix49.avail());": "OBS avail=false",
		"System.debug('OBS ' + RtMix49.nort());":        "OBS EXC|Insert failed. First exception on row 0; first error: REQUIRED_FIELD_MISSING, Required fields are missing: [Category]: [Category]",
		"System.debug('OBS ' + RtMix49.nullrt());":      "OBS EXC|Insert failed. First exception on row 0; first error: INVALID_CROSS_REFERENCE_KEY, Record Type ID: this ID value isn't valid for the user: : [RecordTypeId]",
	} {
		if got := scrubRecordTypeRouteOutcome(runAnonymousRouteProbe(t, index, api, source)); got != want {
			t.Errorf("%s = %q, want %q", source, got, want)
		}
	}
}

// Boundary for NATIVE bla_mixapi_desc_anon49
// standard_recordtype_mixed_api/org.tsv:7 anonymous 49.0, which shows only
// the order 68.0 class first. The 49.0 class runs at 50.0
// (docs/RELEASE_POLICY.md), so the other orders give the same answers.
func TestStandardRecordTypeMixedAPIDescribeOrder(t *testing.T) {
	const api = "49.0"
	index := loadTestIndex(t, recordTypeMixedAPIProject(t, api))
	for source, want := range map[string]string{
		"System.debug('OBS avail=' + RtMix49.avail() + '|' + RtMix68.avail());":         "OBS avail=false|false",
		"String n = RtMix68.nort(); System.debug('OBS avail=' + RtMix49.avail());":      "OBS avail=false",
		"Boolean a = RtMix68.avail(); System.debug('OBS ' + a + '|' + RtMix49.nort());": "OBS false|EXC|Insert failed. First exception on row 0; first error: REQUIRED_FIELD_MISSING, Required fields are missing: [Category]: [Category]",
	} {
		if got := scrubRecordTypeRouteOutcome(runAnonymousRouteProbe(t, index, api, source)); got != want {
			t.Errorf("%s = %q, want %q", source, got, want)
		}
	}
}

// Boundary for NATIVE bla_mixapi_cls68_rt_anon49 and
// bla_mixapi_cls68_upd_anon49 standard_recordtype_mixed_api/org.tsv:6,8
// anonymous 49.0: the reverse chain, 68.0 anonymous Apex calling a 49.0
// class that inserts with RecordTypeId=RT and updates to RT, is not captured
// and keeps the merge-base outcome (accepted). RtW49 is a test-only copy of
// the captured RtW68 at 49.0.
func TestStandardRecordTypeMixedAPIBoundaryAnon68Class49(t *testing.T) {
	const api = "68.0"
	root := recordTypeMixedAPIProject(t, api)
	body, err := os.ReadFile(filepath.Join(recordTypeMixedAPIFixture, "project/force-app/main/default/classes/RtW68.cls"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/RtW49.cls"), strings.ReplaceAll(string(body), "RtW68", "RtW49"))
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/RtW49.cls-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata">
  <apiVersion>49.0</apiVersion>
  <status>Active</status>
</ApexClass>
`)
	index := loadTestIndex(t, root)
	for source, want := range map[string]string{
		"System.debug('OBS ' + RtW49.rt());":  "OBS Category=License",
		"System.debug('OBS ' + RtW49.upd());": "OBS updated",
	} {
		if got := scrubRecordTypeRouteOutcome(runAnonymousRouteProbe(t, index, api, source)); got != want {
			t.Errorf("%s = %q, want merge-base %q", source, got, want)
		}
	}
}
