package apextest

import (
	"reflect"
	"testing"
)

var adjacentEmptySObjectHashAPIs = []string{
	"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0",
	"60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0",
}

func TestAdjacentEmptySObjectHashNativeConformance(t *testing.T) {
	runInnerTypeNativeConformanceWithComparison(t, "adjacent_empty_sobject_hash", "HashAdjacent62Test", func(t *testing.T, got, want any) {
		t.Helper()
		gm, gok := got.(map[string]any)
		wm, wok := want.(map[string]any)
		if !gok || !wok {
			t.Fatal("invalid observation")
		}
		for _, key := range []string{"H01", "H03", "H04"} {
			if !reflect.DeepEqual(gm[key], wm[key]) {
				t.Errorf("%s = %v; native = %v", key, gm[key], wm[key])
			}
		}
	}, adjacentEmptySObjectHashAPIs...)
}
