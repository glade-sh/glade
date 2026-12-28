package dwgo

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

// NATIVE core_values/org.tsv. The caller compares the complete JSON text.
func TestCoreRootsAndPeriodCasts(t *testing.T) {
	const dir = "testdata/core_values/"
	read := func(file string) string {
		t.Helper()
		raw, err := os.ReadFile(dir + file)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	gaps := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(read("gaps.tsv")), "\n")[1:] {
		f := strings.Split(line, "\t")
		gaps[f[0]+"/"+f[1]] = f[3]
	}
	rows := strings.Split(strings.TrimSpace(read("org.tsv")), "\n")[1:]
	if len(rows) != 32 || len(gaps) != 4 {
		t.Fatalf("observations = %d, gaps = %d", len(rows), len(gaps))
	}
	for i, line := range rows {
		f := strings.Split(line, "\t")
		if len(f) != 4 || f[2] != "anonymous" {
			t.Fatal(line)
		}
		id := f[0] + "/" + f[1]
		t.Run(id, func(t *testing.T) {
			var want string
			if err := json.Unmarshal([]byte(f[3]), &want); err != nil {
				t.Fatal(err)
			}
			got, err := Execute(t.Context(), dataweave.Request{Source: read(f[0] + ".dwl"), APIVersion: f[1]})
			if gap, ok := gaps[id]; ok {
				delete(gaps, id)
				var engine *dataweave.EngineError
				if !strings.HasPrefix(want, "!!System.TypeException ") || !errors.As(err, &engine) || !engine.Unsupported || engine.Error() != gap || len(got.Data) != 0 {
					t.Errorf("NATIVE core_values/org.tsv:%d: got %s %v, recorded %s, native %s", i+2, got.Data, err, gap, want)
				}
				return
			}
			if err != nil || string(got.Data) != want {
				t.Errorf("NATIVE core_values/org.tsv:%d: got %s %v, want %s", i+2, got.Data, err, want)
			}
		})
	}
	if len(gaps) != 0 {
		t.Fatalf("unmatched gaps: %v", gaps)
	}
}

func TestStandardExportsAgreeWithLookup(t *testing.T) {
	var e evaluator
	for module, members := range unavailableExports {
		for name := range members {
			if _, ok := e.standard(module, name); ok {
				t.Errorf("%s::%s is unavailable but registered", module, name)
			}
		}
	}
}

func TestPeriodComponentBounds(t *testing.T) {
	for _, text := range []string{"P-4000001D", "PT-2562048H", "PT-2562047H-48M", "PT-0.1234567890S", "P--1D", "PT1H--2M"} {
		if _, err := evalParsePeriod(text); err == nil {
			t.Errorf("accepted %s", text)
		}
	}
	for _, text := range []string{"P-4000000D", "PT-2562047H-47M-16.854775808S", "PT-0.000000001S"} {
		if _, err := evalParsePeriod(text); err != nil {
			t.Errorf("%s: %v", text, err)
		}
	}
}
