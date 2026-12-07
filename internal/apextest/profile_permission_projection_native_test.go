package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProfilePermissionProjectionNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/profile_permission_projection"
	const class = "GladePermissionProjection"
	source, err := os.ReadFile(filepath.Join(dir, "probe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	header, rows, found := strings.Cut(strings.TrimSpace(string(data)), "\n")
	if !found {
		t.Fatal("missing native projection observations")
	}
	projections := strings.Split(header, "\t")[2:]
	for _, row := range strings.Split(rows, "\n") {
		fields := strings.Split(row, "\t")
		if len(fields) != len(projections)+2 {
			t.Fatalf("invalid native projection row %q", row)
		}
		api, route := fields[0], fields[1]
		t.Run(api+"/"+route, func(t *testing.T) {
			body := string(source)
			classSource := "@IsTest private class " + class + " { @IsTest static void probe() {\n" + body + "\n} }"
			index := standardDescribeDeclaredBoundaryIndex(t, api, map[string]string{class: classSource}, nil)
			var got string
			switch route {
			case "anonymous":
				got = runAnonymousRouteProbe(t, index, api, body)
			case "istest":
				got = runIsTestRouteProbe(t, index, class, "probe")
			default:
				t.Fatalf("unknown native projection route %q", route)
			}
			observed, ok := strings.CutPrefix(got, "Assertion Failed: GLADE_PROJECTION|")
			values := strings.Split(observed, "|")
			if !ok || len(values) != len(projections) {
				t.Fatalf("probe did not report the expected projections: %s", got)
			}
			for i, name := range projections {
				if want := fields[i+2]; values[i] != want {
					t.Errorf("%s: native %s, Glade %s", name, want, values[i])
				}
			}
		})
	}
}
