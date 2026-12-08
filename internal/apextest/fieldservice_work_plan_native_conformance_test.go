package apextest

import "testing"

func TestFieldServiceWorkPlanNativeConformance(t *testing.T) {
	runFieldServiceNativeConformance(t, "work_plan", "FieldServiceWorkPlanProbe")
}
