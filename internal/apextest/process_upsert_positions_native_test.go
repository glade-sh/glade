package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProcessUpsertPositionsNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/g2p_process_upsert"
	rows := readReleaseGateTSV(t, filepath.Join(fixture, "org.tsv"), "api,route,case,actual")
	cases := []string{"accepted", "process", "ambiguous", "missing"}
	if len(rows) != 19*len(cases) {
		t.Fatalf("expected four observations at each API 50–68, found %d rows", len(rows))
	}
	source, err := os.ReadFile(filepath.Join(fixture, "probe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	index := loadTestIndex(t, filepath.Join(fixture, "project"))
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			org := capturedFixtureOrg(t, index, api)
			assignCapturedPermissionSets(t, &org, "AlderEntryAccess")
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			_, err := runAnonymousObservation(t, runner, index, string(source), api)
			_, payload, ok := strings.Cut(anonymousAssertionMessage(t, err), "ALDER:")
			observed := strings.Split(payload, ";")
			if !ok || len(observed) != len(cases) {
				t.Fatalf("invalid observation %q", payload)
			}
			for i, name := range cases {
				n := (version-50)*len(cases) + i
				row := rows[n]
				t.Run(name, func(t *testing.T) {
					if row[0] != api || row[1] != "anonymous" || row[2] != name {
						t.Fatalf("unexpected native row %v", row)
					}
					if got, want := observed[i], name+"="+row[3]; got != want {
						t.Errorf("NATIVE partial upsert result positions and surviving records %s/org.tsv:%d %s %s\nGlade %q\nnative %q", fixture, n+2, row[1], api, got, want)
					}
				})
			}
		})
	}
}
