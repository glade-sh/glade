package apextest

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestTaskWhatReferencePrefixNativeConformance(t *testing.T) {
	additionalAPIs := []string{"53.0", "55.0", "56.0", "57.0", "59.0", "63.0", "64.0", "65.0", "66.0", "67.0"}
	replayVMCoreNativeTestsWithAPIs(t, "task-what-reference-prefix", 13+2*len(additionalAPIs), "json-c4e2cecb9c13f7fcfd5a3bd4", additionalAPIs, 51, 62)
}

func TestTaskWhatFullReferenceOrderNativeConformance(t *testing.T) {
	dir := "testdata/conformance/task-what-reference-prefix/r3g5-5"
	rows := readVMCoreNativeTSV(t, dir, "org.tsv")
	if len(rows) != 20 {
		t.Fatalf("expected 19 native rows, got %d", len(rows)-1)
	}
	const class = "G5TaskProbe.cls"
	source := vmCoreNeighborSource(t, dir, class)
	scratchDef := vmCoreNeighborSource(t, dir+"/..", "project-scratch-def.json")
	for _, row := range rows[1:] {
		api := row[1]
		t.Run(api, func(t *testing.T) {
			runVMCoreSavedTest(t, class, source, scratchDef, api, vmCoreNeighborAssert("full", "G5|", row[5]))
		})
	}
}

func TestTaskWhatCustomReferenceOrderNativeConformance(t *testing.T) {
	const family = "testdata/conformance/task-what-reference-prefix"
	plain := map[string][]string{}
	for _, row := range readVMCoreNativeTSV(t, family+"/r3g5-5", "org.tsv")[1:] {
		plain[row[1]] = strings.Split(row[5], ",")
	}
	dir := family + "/r3g5-7"
	rows := readVMCoreNativeTSV(t, dir, "org.tsv")
	if len(rows) != 20 {
		t.Fatalf("expected 19 native rows, got %d", len(rows)-1)
	}
	const class = "G5TaskVectorProbe.cls"
	const object = "G5CitrineTarget__c"
	source := vmCoreNeighborSource(t, dir, class)
	scratchDef := vmCoreNeighborSource(t, family, "project-scratch-def.json")
	for _, row := range rows[1:] {
		api := row[1]
		t.Run(api, func(t *testing.T) {
			result := strings.Split(row[5], ",")
			if len(result) != 3 || result[0] != "customTarget=true" || result[2] != "remainingOrderEqualsPlain=true" {
				t.Fatalf("invalid native observation %q", row[5])
			}
			position, err := strconv.Atoi(strings.TrimPrefix(result[1], "position="))
			base, ok := plain[api]
			if err != nil || !ok || position < 1 || position > len(base)+1 {
				t.Fatalf("invalid native position at %s: %q", api, row[5])
			}
			vector := slices.Insert(slices.Clone(base), position-1, object)
			want := vmCoreNeighborAssert("compareEntireOrder", "G5|", "dynamicSame=true,helperSame=true,direct="+strings.Join(vector, ","))
			runVMCoreSavedTestWithProject(t, class, source, scratchDef, api, want, func(root string) {
				writeVMCoreNeighborClass(t, root, dir, "G5TaskVectorHelperProbe.cls", api)
				file := object + ".object-meta.xml"
				writeFile(t, root+"/force-app/main/default/objects/"+object+"/"+file, string(vmCoreNeighborSource(t, dir, file)))
			})
		})
	}
}
