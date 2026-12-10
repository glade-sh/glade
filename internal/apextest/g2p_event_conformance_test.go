package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

func TestG2PCartAndEventNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/g2p_events"
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, path))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	oracle := csv.NewReader(strings.NewReader(read("org-g2p-022.tsv")))
	oracle.Comma = '\t'
	oracle.LazyQuotes = true
	rows, err := oracle.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	behaviors := map[string]string{
		"G2PCart":         "Cart ID spelling",
		"G2PPubOne":       "populated standard event publication",
		"G2PPubList":      "concrete standard event list publication",
		"G2PPartial":      "partial insert of an erased populated event",
		"G2PQuotaControl": "custom event quota control",
		"G2PQuotaStd":     "standard event quota consumption",
		"G2PQuotaMixed":   "shared custom and standard event quota",
	}
	if len(rows) != 1+19*len(behaviors) || !slices.Equal(rows[0], []string{"api", "route", "class", "observation"}) {
		t.Fatalf("incomplete native event and Cart observations: %d rows", len(rows))
	}
	seen := map[string]bool{}
	for i, row := range rows[1:] {
		api, route, name := row[0], row[1], row[2]
		versionText, hasDecimal := strings.CutSuffix(api, ".0")
		version, err := strconv.Atoi(versionText)
		stem, hasSuffix := strings.CutSuffix(name, versionText)
		if err != nil || !hasDecimal || version < 50 || version > 68 || route != "isTest" || !hasSuffix || behaviors[stem] == "" || seen[name] {
			t.Fatalf("invalid native cell at row %d", i+2)
		}
		seen[name] = true
		t.Run(fmt.Sprintf("NATIVE %s internal/apextest/%s/org-g2p-022.tsv:%d %s %s", behaviors[stem], dir, i+2, route, api), func(t *testing.T) {
			root := t.TempDir()
			target := filepath.Join(root, "force-app/main/default")
			const event = "G2PQuota__e"
			writeFile(t, filepath.Join(root, "sfdx-project.json"), read("sources/sfdx-project.json"))
			writeFile(t, filepath.Join(target, "objects", event, event+".object-meta.xml"), read("sources/"+event+".object-meta.xml"))
			source := strings.ReplaceAll(read("sources/"+stem+"50.cls"), stem+"50", name) + "\n"
			writeFile(t, filepath.Join(target, "classes", name+".cls"), source)
			metadata := strings.ReplaceAll(read("sources/G2PCart50.cls-meta.xml"), "50.0", api)
			writeFile(t, filepath.Join(target, "classes", name+".cls-meta.xml"), metadata)
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native accepted class: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			result := Run(index, Options{SelectedClasses: []string{name}, SelectedMethod: "probe", Parallelism: 1, NoDiskCache: true})
			if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
				t.Fatalf("missing probe: %+v", result.Summary())
			}
			problem := result.Suites[0].Cases[0].Problem
			if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
				t.Fatalf("missing observation: %+v", problem)
			}
			_, body, ok := strings.Cut(problem.Message, "G2P|")
			var got, want map[string]string
			if !ok || json.Unmarshal([]byte(body), &got) != nil || json.Unmarshal([]byte(row[3]), &want) != nil || len(want) == 0 {
				t.Fatalf("invalid observation %q for %q", body, row[3])
			}
			if !maps.Equal(canonicalEventUUIDs(got), canonicalEventUUIDs(want)) {
				t.Fatalf("native: %v\nGlade: %v", want, got)
			}
		})
	}
}

var g2pEventUUID = regexp.MustCompile(`\b[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}\b`)

// An enqueued event has a fresh UUID. Preserve UUID syntax and identity
// across all SaveResults in the transaction while comparing the observations.
func canonicalEventUUIDs(values map[string]string) map[string]string {
	ids := map[string]string{}
	canonical := make(map[string]string, len(values))
	for _, key := range slices.Sorted(maps.Keys(values)) {
		canonical[key] = g2pEventUUID.ReplaceAllStringFunc(values[key], func(uuid string) string {
			if label, exists := ids[uuid]; exists {
				return label
			}
			label := fmt.Sprintf("<event UUID %d>", len(ids)+1)
			ids[uuid] = label
			return label
		})
	}
	return canonical
}
