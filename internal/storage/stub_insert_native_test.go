package storage

import (
	"encoding/csv"
	"os"
	"slices"
	"strconv"
	"testing"
)

// Each case supplies the same fields as the native insert and compares the
// remaining requirements as a set. The DML layer controls error order.
func TestStubInsertRequirementsFromNativeRows(t *testing.T) {
	for _, tc := range []struct {
		object   string
		supplied string
		missing  []string
	}{
		// ../apextest/testdata/conformance/standard_insert_validation/shift-time-bounds/org.tsv, both_omitted.
		{"Shift", "", []string{"EndTime", "StartTime"}},
		// ../dml/testdata/conformance/g3_required_fields, API 68 Status control.
		{"MessagingSession", "Status", []string{"MessagingChannelId", "MessagingEndUserId"}},
		// The API 50 NullProbe62_06.m04 row in the same fixture supplies Name.
		{"WorkPlan", "Name", []string{"ParentRecordId"}},
	} {
		t.Run(tc.object, func(t *testing.T) {
			var missing []string
			VisitStandardStubRequiredInsertFields(tc.object, func(field string) {
				if field != tc.supplied {
					missing = append(missing, field)
				}
			})
			slices.Sort(missing)
			if !slices.Equal(missing, tc.missing) {
				t.Fatalf("missing fields = %v, want %v", missing, tc.missing)
			}
		})
	}
}

func TestObjectWriteFacetsFromNativeDescribe(t *testing.T) {
	capture, err := os.Open("../vm/testdata/conformance/g1_object_write_eligibility/describe-org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer capture.Close()
	reader := csv.NewReader(capture)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 5
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 7 {
		t.Fatalf("native describe rows = %d, want header and six observations: %v", len(rows), err)
	}
	for _, row := range rows[1:] {
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			got := StandardObjectDescribeWriteAccess(row[0])
			facets := []string{strconv.FormatBool(got.Createable), strconv.FormatBool(got.Updateable), strconv.FormatBool(got.Deletable)}
			if !slices.Equal(facets, row[2:]) {
				t.Fatalf("createable/updateable/deletable = %v, native = %v", facets, row[2:])
			}
		})
	}
}
