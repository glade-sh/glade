package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// Compare the entire assertion, binding only a successful operation's UUID.
// A publication gets a fresh identity even when the next transaction runs
// exactly the same test against the same initial org state.
func TestPlatformEventAcknowledgementsNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "share_mdt_event_runas")
	file, err := os.Open(filepath.Join(dir, "acknowledgements", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 6
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}

	ack := regexp.MustCompile(`((?:pub|insImm)=true:1:OPERATION_ENQUEUED:)([0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12});`)
	bind := func(t *testing.T, message string, count int, seen map[string]bool) string {
		t.Helper()
		matches := ack.FindAllStringSubmatch(message, -1)
		if len(matches) != count {
			t.Fatalf("want %d UUIDv4 acknowledgements, got %q", count, message)
		}
		for _, m := range matches {
			if seen[m[2]] {
				t.Fatalf("reused event acknowledgement %q", m[2])
			}
			seen[m[2]] = true
		}
		return ack.ReplaceAllString(message, "${1}<uuid>;")
	}

	byAPI := make(map[string][][]string)
	for _, row := range rows[1:] {
		byAPI[row[0]] = append(byAPI[row[0]], row)
	}
	nativeIDs := make(map[string]bool)
	localIDs := make(map[string]bool)
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			expected := byAPI[api]
			if len(expected) == 0 {
				t.Fatalf("missing native outcome at %s", api)
			}
			count := 2
			if version >= 67 {
				count = 0
			}
			want := bind(t, expected[0][5], count, nativeIDs)
			for _, row := range expected[1:] {
				if row[2] != expected[0][2] || row[3] != expected[0][3] || row[4] != expected[0][4] || bind(t, row[5], count, nativeIDs) != want {
					t.Fatalf("native repeat disagrees at %s", row[1])
				}
			}

			project := loadShareMdtProject(t, dir, api)
			opts := Options{SelectedClasses: []string{"EvtProbeTest"}, SelectedMethod: "evt", NoDiskCache: true}
			for run := 1; run <= 2; run++ {
				result := Run(project.index, opts)
				if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
					t.Fatalf("expected one EvtProbeTest.evt result, got %+v", result.Summary())
				}
				got := result.Suites[0].Cases[0]
				if got.MethodName != expected[0][2] || string(got.Status) != expected[0][3] || got.Problem == nil || got.Problem.Type != expected[0][4] {
					t.Fatalf("run %d method outcome differs from %s: %+v", run, expected[0][1], got)
				}
				if actual := bind(t, got.Problem.Message, count, localIDs); actual != want {
					t.Fatalf("run %d differs from %s\n got %s\nwant %s", run, expected[0][1], actual, want)
				}
			}
		})
	}
}
