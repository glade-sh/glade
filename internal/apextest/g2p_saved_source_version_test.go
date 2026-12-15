package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
)

func TestSavedApexMetadataVersionNative(t *testing.T) {
	const base = "testdata/conformance"
	const source = base + "/g2p_source_versions/org.tsv"
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(base+"/r4g2_child_query/project")); err != nil {
		t.Fatal(err)
	}
	rows := readNativeTSV(t, source)
	if len(rows) != 27 {
		t.Fatalf("expected three components at each of nine metadata versions, got %d rows", len(rows))
	}
	defaults := filepath.Join(root, "force-app/main/default")
	components := []struct{ prefix, template string }{
		{"G2P580HelperV", "g2p_apex/source/G2P580HelperV50.cls"},
		{"G2P593HelperV", "g2p_child_queries/G2P593HelperVVersion.cls"},
		{"G2PVersionV", ""},
	}
	filenames := make([]string, len(rows))
	for i, row := range rows {
		major := strconv.Itoa(1 + i/len(components))
		probe := components[i%len(components)]
		name, api := probe.prefix+major, major+".0"
		if row["api"] != api || row["component"] != name || row["route"] != "metadataDeploy" {
			t.Fatalf("unexpected observation at %s:%d", source, i+2)
		}
		dir, file, kind := "triggers", name+".trigger", "ApexTrigger"
		body := "trigger " + name + " on Account (after undelete) {}"
		if probe.template != "" {
			dir, file, kind = "classes", name+".cls", "ApexClass"
			template := readTestFile(t, filepath.Join(base, probe.template))
			original := strings.TrimSuffix(filepath.Base(probe.template), ".cls")
			body = strings.ReplaceAll(template, original, name)
		}
		target := filepath.Join(defaults, dir, file)
		writeFile(t, target, body)
		writeFile(t, target+"-meta.xml", fmt.Sprintf(`<%[1]s xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%[2]s</apiVersion><status>Active</status></%[1]s>`, kind, api))
		filenames[i] = file
	}
	result := sema.Analyze(loadTestIndex(t, root))
	messages := map[string][]string{}
	for _, d := range result.Diagnostics {
		if d.Severity == diagnostic.Error {
			file := filepath.Base(d.File)
			messages[file] = append(messages[file], nativeDiagnosticText(d))
		}
	}
	for i, filename := range filenames {
		row := rows[i]
		citation := fmt.Sprintf("NATIVE saved component API validation internal/apextest/%s:%d %s %s", source, i+2, row["route"], row["api"])
		t.Run(filename, func(t *testing.T) {
			got := "compiled"
			if errors := messages[filename]; len(errors) != 0 {
				got = strings.Join(errors, " | ")
			}
			if got != row["observation"] {
				t.Fatalf("%s: got %q, want %q", citation, got, row["observation"])
			}
		})
	}
}
