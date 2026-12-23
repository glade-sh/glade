package apextest

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// NATIVE AccountPartner.OpportunityId null order internal/apextest/testdata/conformance/saved_lookup_inputs/recapture-1221/org.tsv:2 istest 50.0
// NATIVE MessagingChannel.TargetQueueId fresh-org Group internal/apextest/testdata/conformance/saved_lookup_inputs/recapture-1221/org.tsv:209 istest 67.0
// NATIVE OutgoingEmailRelation.RelationId internal error internal/apextest/testdata/conformance/saved_lookup_inputs/recapture-1221/org.tsv:249 istest 50.0

// recaptureChunk matches one test method of a chunked recapture row: the
// platform cuts an assert message near 4000 characters, so the long probes
// report their lines as chunk k of n from separate test methods (cNN).
var recaptureChunk = regexp.MustCompile(`(?:^|; )c\d\d=\w+ [^|]*?CAPTURE(\d+)/(\d+)\|`)

// recaptureLines returns the lines a recapture row recorded, whether the
// row is a native internal error (gack), and false when the outcome holds
// no capture at all.
func recaptureLines(outcome string) (lines []string, gack bool, ok bool) {
	if strings.Contains(outcome, "Internal Salesforce Error") {
		return nil, true, true
	}
	if _, rest, found := strings.Cut(outcome, "CAPTURE|"); found {
		return strings.Split(rest, `\n`), false, true
	}
	matches := recaptureChunk.FindAllStringSubmatchIndex(outcome, -1)
	if len(matches) == 0 {
		return nil, false, false
	}
	parts := map[int]string{}
	total := 0
	for i, m := range matches {
		end := len(outcome)
		if i+1 < len(matches) {
			end = matches[i+1][0]
		}
		k, _ := strconv.Atoi(outcome[m[2]:m[3]])
		n, _ := strconv.Atoi(outcome[m[4]:m[5]])
		if total != 0 && n != total {
			return nil, false, false
		}
		total = n
		parts[k] = outcome[m[1]:end]
	}
	for k := 0; k < total; k++ {
		part, found := parts[k]
		if !found {
			return nil, false, false
		}
		if part != "" {
			lines = append(lines, strings.Split(part, `\n`)...)
		}
	}
	return lines, false, true
}

// TestSavedLookupInputsRecapture1221 replays the 12-21 native recapture of
// the 29 family-2 groups that ledger L5-P2g handed to capture. Each cell
// either matches Glade or is listed in glade-differs.tsv; the list must be
// exact, so a fix removes its cells and a regression cannot add any.
func TestSavedLookupInputsRecapture1221(t *testing.T) {
	const fixture = "testdata/conformance/saved_lookup_inputs"
	const dir = fixture + "/recapture-1221"
	rows, err := readTSV(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	listed, err := readTSV(filepath.Join(dir, "glade-differs.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	wantDiff := map[string]string{}
	for _, row := range listed[1:] {
		wantDiff[row[0]+"\t"+row[1]] = row[2]
	}
	helper := readFixtureFile(t, filepath.Join(fixture, "OracleNullOrder.cls"))
	if len(rows) != 1+27*19 {
		t.Fatalf("found %d recapture rows, want %d", len(rows)-1, 27*19)
	}
	gotDiff := map[string]string{}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		type cell struct {
			probe string
			want  []string
			gack  bool
		}
		cells := map[string]cell{}
		for _, row := range rows[1:] {
			if row[1] != api {
				continue
			}
			lines, gack, ok := recaptureLines(row[5])
			if !ok {
				t.Fatalf("%s %s: no capture in the recorded outcome", api, row[0])
			}
			class := fmt.Sprintf("Recap%02d", len(cells))
			cells[class] = cell{probe: row[0], want: lines, gack: gack}
		}
		if len(cells) != 27 {
			t.Fatalf("%s: found %d probes, want 27", api, len(cells))
		}
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
		writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
		writeClass := func(name, source string) {
			path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
			writeFile(t, path, source)
			writeFile(t, path+"-meta.xml", gapClassMeta(api))
		}
		writeClass("OracleNullOrder", helper)
		for class, c := range cells {
			obj, field, _ := strings.Cut(strings.TrimPrefix(c.probe, "null-order-"), "-")
			writeClass(class, fmt.Sprintf("@IsTest private class %s {\n@IsTest static void probe(){OracleNullOrder.probe('%s','%s');}\n}", class, obj, field))
		}
		got := map[string][]string{}
		Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, debugSink: func(c, _ string, lines []string) { got[c] = slices.Clone(lines) }})
		for class, c := range cells {
			key := api + "\t" + c.probe
			switch {
			case c.gack:
				gotDiff[key] = "gack"
			case !slices.Equal(got[class], c.want):
				gotDiff[key] = "lines"
			}
		}
	}
	var report []string
	for key, kind := range gotDiff {
		if wantDiff[key] != kind {
			report = append(report, fmt.Sprintf("differs but not listed (or listed as %q): %s\t%s", wantDiff[key], key, kind))
		}
	}
	for key, kind := range wantDiff {
		if _, found := gotDiff[key]; !found {
			report = append(report, fmt.Sprintf("listed but now matches native: %s\t%s", key, kind))
		}
	}
	sort.Strings(report)
	for _, line := range report {
		t.Error(line)
	}
}
