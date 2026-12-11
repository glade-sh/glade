package sema

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestFileEventSourceTypePrecedesStandardObjectVersionGate(t *testing.T) {
	for _, tc := range []struct {
		name   string
		member string
	}{
		{name: "top-level"},
		{name: "nested", member: "public class FileEvent {}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const api = "56.0"
			root := t.TempDir()
			writeClass := func(name, source string) string {
				path := filepath.Join(root, name+".cls")
				writeSemaFile(t, path, source)
				writeSemaFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
				return path
			}
			files := []string{writeClass("FileEventProbe", "public class FileEventProbe { "+tc.member+`
				public static void run() {
					List<FileEvent> events = new List<FileEvent>{new FileEvent()};
				}
			}`)}
			if tc.member == "" {
				files = append(files, writeClass("FileEvent", "public class FileEvent {}"))
			}
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: files}, schema.Schema{})
			if result := Analyze(index); result.HasErrors() {
				t.Fatalf("source FileEvent must compile at API %s: %v", api, result.Diagnostics)
			}
		})
	}
}
