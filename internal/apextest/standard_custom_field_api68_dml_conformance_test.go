package apextest

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

const standardCustomFieldDMLDenial = "System.DmlException:Operation failed due to fields being inaccessible on Sobject Account, check errors on Exception or Result! "

func TestStandardCustomFieldAdminAPI68DMLNativeConformance(t *testing.T) {
	// F5 native grid samples aae7ed087d, cd3b1be9c3 and e5a56be9b6
	// cover both Account text fields at API 68, including the field with an
	// unassigned permission set. The fixtures differ only by class name.
	root := t.TempDir()
	copyTree(t, "testdata/conformance/standard_custom_field_admin/project", root, "68.0")
	index := loadTestIndex(t, root)
	for _, method := range []string{"aA_ins", "aB_ins", "aA_upd", "aB_upd", "aA_dbit", "aB_dbit"} {
		t.Run(method, func(t *testing.T) {
			got := standardCustomFieldDMLObservation(t, index, "FlsTest67", method)
			dmlResult, _, _ := strings.Cut(got, " stored=")
			if dmlResult != standardCustomFieldDMLDenial {
				t.Fatalf("native DML=%q, Glade=%q", standardCustomFieldDMLDenial, dmlResult)
			}
		})
	}
}

func TestStandardCustomFieldRunAsAPI68DMLNativeConformance(t *testing.T) {
	// F5 API 68 grid: default insert, list insert, update and upsert
	// report the same exception for both Standard User permission shapes.
	root := t.TempDir()
	copyTree(t, "testdata/conformance/standard_custom_field_policy/project", root, "68.0")
	index := loadTestIndex(t, root)
	for _, principal := range []string{"Anops", "B"} {
		for _, op := range []string{"ins_def", "ins_list_def", "upd_def", "ups_def"} {
			method := principal + "_" + op
			t.Run(method, func(t *testing.T) {
				got := standardCustomFieldDMLObservation(t, index, "PolicyProbe67", method)
				if strings.TrimSpace(got) != strings.TrimSpace(standardCustomFieldDMLDenial) {
					t.Fatalf("native DML=%q, Glade=%q", standardCustomFieldDMLDenial, got)
				}
			})
		}
	}
}

func standardCustomFieldDMLObservation(t *testing.T, index typesys.Index, class, method string) string {
	t.Helper()
	run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
		t.Fatalf("missing runner observation: %+v", run.Summary())
	}
	message := run.Suites[0].Cases[0].Problem.Message
	_, got, ok := strings.Cut(message, " => ")
	if !ok {
		t.Fatalf("invalid runner observation: %s", message)
	}
	return got
}
