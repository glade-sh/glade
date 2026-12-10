package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestWorkPlanParentRecordNativeConformance(t *testing.T) {
	replayTier2LookupCapture(t, "nulls_order_remaining_lookup", "workplan-parentrecord-required", "force-app/main/default/classes", "NullCore62")
	var workPlanRows []map[string]string
	for _, row := range readNativeTSV(t, "../dml/testdata/conformance/g3_required_fields/org.tsv") {
		if row["entry"] == "NullProbe62_06.m04" {
			workPlanRows = append(workPlanRows, row)
		}
	}
	replayTier2LookupRows(t, "testdata/conformance/nulls_order_remaining_lookup/force-app/main/default/classes", "NullCore62", workPlanRows)
}

// The retry fixture supplies each WorkOrderLineItem as ParentRecordId and the
// corresponding WorkOrderId. The messaging fixture captures two
// WorkOrder parents and one MessagingSession parent without WorkOrderId.
func TestWorkPlanParentRecordInsertNativeConformance(t *testing.T) {
	const messagingFixture = "testdata/conformance/nulls_order_workplan_messaging"
	scratchDefinition, err := os.ReadFile(filepath.Join(messagingFixture, "scratch-def.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			suffix := strings.TrimSuffix(api, ".0")
			got := runTier2LookupMethod(t, "testdata/conformance/nulls_order_workplan_retry_lookup/force-app/main/default/classes",
				api, "NullProbe"+suffix+"_00", "m00", "NullCore"+suffix)
			_, body, found := strings.Cut(got, "|{")
			var obs map[string]struct {
				ASC                     string
				Skip                    string
				SavedParentType         string
				SavedOrderMatchesParent bool
				SavedLinePresent        bool
			}
			if !found || json.Unmarshal([]byte("{"+body), &obs) != nil || obs["WorkOrderLineItemId"].ASC != "NLH" {
				t.Fatalf("expected valid WorkOrderLineItem parents to insert: %s", got)
			}

			order := obs["WorkOrderId"]
			if order.Skip != "null input became populated" || order.SavedParentType != "WorkOrder" ||
				!order.SavedOrderMatchesParent || order.SavedLinePresent {
				t.Fatalf("expected the explicit null WorkOrderId to become the parent WorkOrder ID: %s", got)
			}

			got = runTier2LookupMethod(t, filepath.Join(messagingFixture, "classes"),
				api, "WorkPlanProbe"+suffix, "probe", "NullCore"+suffix,
				nativeBoundaryMetadata{scratchDefinition: string(scratchDefinition)})
			_, body, found = strings.Cut(got, "|{")
			var parents struct {
				Rows struct {
					Inserts   []string
					Distinct  int
					SavedNull bool
				}
			}
			if !found || json.Unmarshal([]byte("{"+body), &parents) != nil ||
				!slices.Equal(parents.Rows.Inserts, []string{"OK", "OK", "OK"}) ||
				parents.Rows.Distinct != 2 || !parents.Rows.SavedNull {
				t.Fatalf("expected WorkOrderId to be populated for the two WorkOrder parents: %s", got)
			}
		})
	}
}
