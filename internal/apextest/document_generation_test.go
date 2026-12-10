package apextest

import (
	"crypto/sha256"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestDocumentBodyChangesRuntimeMetadataGeneration(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	folder := filepath.Join(root, "force-app/main/default/documents/Assets")
	writeFile(t, folder+".documentFolder-meta.xml", `<DocumentFolder><name>Assets</name></DocumentFolder>`)
	writeFile(t, filepath.Join(folder, "Notes.document-meta.xml"), `<Document><name>Notes</name></Document>`)
	writeFile(t, filepath.Join(folder, "NoBody.document-meta.xml"), `<Document><name>NoBody</name></Document>`)
	path := filepath.Join(folder, "Notes.txt")
	for _, contents := range []string{"first", "later"} {
		writeFile(t, path, contents)
		p, err := project.Load(root)
		if err != nil {
			t.Fatal(err)
		}
		sources := newSourceCache()
		sources.seedProjectSnapshot(&p)
		generation := runtimeMetadataGeneration{inputs: map[string]typesys.ApexMetadataInput{}}
		if err := sources.captureProjectRuntimeMetadata(typesys.Index{Project: typesys.ProjectInfo{Root: root}}, &generation); err != nil {
			t.Fatal(err)
		}
		want := typesys.ApexMetadataInput{Present: true, Digest: sha256.Sum256([]byte(contents))}
		if got := generation.inputs[path]; got != want {
			t.Fatalf("Document body input = %+v, want %+v", got, want)
		}
		body, err := sources.readCapturedProjectMetadata(path)
		if err != nil || string(body) != contents {
			t.Fatalf("captured Document body = %q, error = %v, want %q", body, err, contents)
		}
	}
}
