package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"github.com/glade-sh/glade/internal/testreport"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestTier2ProfileCreateableNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/profile_license_create_describe/tier2"
	classes := tier2ProbeClasses(t, dir)
	for _, name := range []string{"org.tsv", "boundary.tsv"} {
		for _, row := range tier2NativeRows(t, filepath.Join(dir, name)) {
			t.Run(name+"/"+row[1], func(t *testing.T) {
				debug, _ := runTier2SavedProbe(t, row[1], classes, "VersionProbef7fcb3af2ec2", "probe")
				want := tier2NativeObservation(t, row[len(row)-1]).Debug
				if len(debug) != 1 || len(want) != 1 {
					t.Fatalf("expected one debug line, Glade %q, native %q", debug, want)
				}
				compareTier2DebugJSON(t, debug[0], want[0])
			})
		}
	}
}

type tier2Observation struct {
	Debug     []string `json:"debug"`
	Message   string   `json:"message"`
	Exception string   `json:"exception_type"`
}

func tier2NativeObservation(t *testing.T, payload string) tier2Observation {
	t.Helper()
	var observations []tier2Observation
	if err := json.Unmarshal([]byte(payload), &observations); err != nil || len(observations) != 1 {
		t.Fatalf("invalid single-method native observation: %v: %s", err, payload)
	}
	return observations[0]
}

func tier2NativeRows(t *testing.T, path string) [][]string {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatalf("missing native rows in %s: %v", path, err)
	}
	return rows[1:]
}

func tier2ProbeClasses(t *testing.T, path string) map[string]string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(path, "*.cls"))
	if err != nil || len(files) == 0 {
		t.Fatalf("missing probe classes in %s: %v", path, err)
	}
	classes := make(map[string]string, len(files))
	for _, file := range files {
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		classes[strings.TrimSuffix(filepath.Base(file), ".cls")] = string(source)
	}
	return classes
}

func runTier2SavedProbe(t *testing.T, api string, classes map[string]string, class, method string) ([]string, *testreport.Problem) {
	t.Helper()
	return runTier2SavedProbeWithShape(t, api, classes, class, method, `{"edition":"Developer"}`)
}

func runTier2SavedProbeWithShape(t *testing.T, api string, classes map[string]string, class, method, scratchDefinition string) ([]string, *testreport.Problem) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), scratchDefinition)
	for name, source := range classes {
		path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
		writeFile(t, path, source)
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	}
	index := loadTestIndex(t, root)
	var debug []string
	run := Run(index, Options{
		SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1,
		debugSink: func(_, _ string, lines []string) { debug = append(debug, lines...) },
	})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("expected one result for %s.%s: %+v", class, method, run.Summary())
	}
	return debug, run.Suites[0].Cases[0].Problem
}

func compareTier2DebugJSON(t *testing.T, got, want string) {
	t.Helper()
	decode := func(line string) any {
		line = strings.Replace(line, "&#124;", "|", 1)
		_, payload, found := strings.Cut(line, "|")
		var value any
		if !found || json.Unmarshal([]byte(payload), &value) != nil {
			t.Fatalf("invalid debug observation %q", line)
		}
		return value
	}
	if got, want := decode(got), decode(want); !reflect.DeepEqual(got, want) {
		t.Fatalf("native = %v; Glade = %v", want, got)
	}
}
