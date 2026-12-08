package sema

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestSavedCustomMetadataStampVersions(t *testing.T) {
	native, err := os.Open("testdata/custom_metadata_stamp/native.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer native.Close()

	source, err := os.ReadFile("../apextest/testdata/conformance/metadata_language_population/project/force-app/main/default/classes/MetadataFieldProbe.cls")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	path := filepath.Join(root, "MetadataFieldProbe.cls")
	writeSemaFile(t, path, string(source))
	decoder := json.NewDecoder(native)
	for api := 50; api <= 68; api++ {
		var row struct {
			API    string
			Native json.RawMessage
		}
		if err := decoder.Decode(&row); err != nil || row.API != fmt.Sprintf("%d.0", api) {
			t.Fatalf("missing native deployment at API %d: %v", api, err)
		}
		t.Run(row.API, func(t *testing.T) {
			var want []string
			if row.Native[0] == '{' {
				var deploy struct {
					Errors []struct {
						FullName                 string
						LineNumber, ColumnNumber int
						Problem                  string
					}
				}
				if err := json.Unmarshal(row.Native, &deploy); err != nil {
					t.Fatal(err)
				}
				for _, d := range deploy.Errors {
					if d.FullName == "MetadataFieldProbe" {
						want = append(want, fmt.Sprintf("%d:%d %s", d.LineNumber, d.ColumnNumber, d.Problem))
					}
				}
			}
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: row.API, ApexFiles: []string{path}}, schema.Schema{Objects: []schema.Object{{Name: "CaptureRule__mdt"}}})
			var got []string
			for _, d := range Analyze(index).Diagnostics {
				if d.Severity != diagnostic.Error {
					continue
				}
				pos := d.NativePosition
				if pos == nil && d.HasNativeTokenRange && d.Range != nil {
					pos = &d.Range.Start
				}
				if pos == nil {
					t.Fatalf("missing deployment position for %q", d.Message)
				}
				got = append(got, fmt.Sprintf("%d:%d %s", pos.Line, pos.Column, d.NativeMessage))
			}
			slices.Sort(want)
			slices.Sort(got)
			if !slices.Equal(want, got) {
				t.Fatalf("native %q, got %q", want, got)
			}
		})
	}
}
