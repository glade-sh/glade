package typesys

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/project"
)

func TestProjectSymbolFilesWithManySiblingProjects(t *testing.T) {
	const rootEnv = "GLADE_TEST_SYMBOL_NAMESPACE_ROOT"
	root := os.Getenv(rootEnv)
	if root == "" {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestProjectSymbolFilesWithManySiblingProjects$")
		// Keep the cost bound independent of the host's worker count.
		cmd.Env = append(os.Environ(), rootEnv+"="+t.TempDir(), "GOMAXPROCS=1")
		output, err := cmd.CombinedOutput()
		if ctx.Err() != nil {
			t.Fatal("indexing Apex files across sibling projects exceeded 30s")
		}
		if err != nil {
			t.Fatalf("indexing subprocess: %v\n%s", err, output)
		}
		return
	}
	p := project.Project{Root: root, SourceNamespaceRoots: map[string]string{root: "outer"}}
	// An ancestor package directory can collect many sibling manifests. Only
	// the nearest ancestor of a given class can supply its namespace.
	for i := 0; i < 30000; i++ {
		p.SourceNamespaceRoots[filepath.Join(root, strconv.Itoa(i))] = "sibling"
	}
	dir := filepath.Join(root, "nested")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	p.SourceNamespaceRoots[dir] = ""
	for i := 0; i < 4096; i++ {
		name := "A" + strconv.Itoa(i)
		path := filepath.Join(dir, name+".cls")
		if err := os.WriteFile(path, []byte("public class "+name+" {}"), 0644); err != nil {
			t.Fatal(err)
		}
		p.ApexFiles = append(p.ApexFiles, path)
	}
	files := projectSymbolFiles(nil, p, false, "fallback", "", nil, NewWorkspaceSources())
	if len(files) != len(p.ApexFiles) {
		t.Fatalf("indexed %d files, want %d", len(files), len(p.ApexFiles))
	}
	for i, file := range files {
		if len(file.Types) != 1 || file.Types[0].File != p.ApexFiles[i] || file.Types[0].Namespace != "" {
			t.Fatalf("unexpected symbols for %s: %v", p.ApexFiles[i], file.Types)
		}
	}
}
