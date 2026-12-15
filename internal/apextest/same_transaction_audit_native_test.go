package apextest

import (
	"strings"
	"testing"
	"time"
)

func TestSameTransactionUpdateNativeTimestamps(t *testing.T) {
	seed := time.Date(2024, 3, 12, 10, 14, 27, 0, time.UTC)
	second := func(t *testing.T, message string) int64 {
		t.Helper()
		payload, ok := strings.CutPrefix(message, "Assertion Failed: T4|TEST6|")
		fields := strings.Split(payload, "|")
		if !ok || len(fields) != 6 {
			t.Fatal("invalid updateSameTransaction observation", message)
		}
		start := auditMillis(t, fields[0])
		for _, field := range fields[1:] {
			if auditMillis(t, field) != start {
				t.Fatalf("audit timestamps differ: %s", payload)
			}
		}
		return start
	}
	checkRepeatedSavedAssertions(t, "U0194", "re_timestamps/project/force-app/main/default/classes", 50, 68, []string{"TsProbe.updateSameTransaction"}, func(t *testing.T, got string, native []string) {
		var starts []int64
		for _, row := range native {
			starts = append(starts, second(t, row))
		}
		actual := second(t, got)
		checkNativeConstant(t, "transaction start", actual, starts)
		if actual != seed.UnixMilli() {
			t.Fatalf("audit timestamps = %d, seeded clock = %d", actual, seed.UnixMilli())
		}
	}, seed.Format(time.RFC3339))
}
