package repoguard

import (
	"go/ast"
	"go/build"
	"go/token"
	"path/filepath"
	"testing"
)

func TestStartupCacheWarningBuildConstraints(t *testing.T) {
	dir := filepath.Join(repoRoot(t), "internal", "gladecli")
	files, err := filepath.Glob(filepath.Join(dir, "test_cache_warning*_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, goos := range []string{"windows", "linux"} {
		t.Run(goos, func(t *testing.T) {
			target := build.Default
			target.GOOS = goos
			target.CgoEnabled = false
			tests := make(map[string]bool)
			for _, path := range files {
				included, err := target.MatchFile(dir, filepath.Base(path))
				if err != nil {
					t.Fatal(err)
				}
				if !included {
					continue
				}
				file, err := parseRepoGoFileForStructuralGuards(token.NewFileSet(), path)
				if err != nil {
					t.Fatal(err)
				}
				for _, decl := range file.Decls {
					if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil {
						tests[fn.Name.Name] = true
					}
				}
			}
			const fifoTest = "TestRedirectedTestSkipsStartupCacheStatus"
			if got, want := tests[fifoTest], goos == "linux"; got != want {
				t.Errorf("%s selected = %t, want %t", fifoTest, got, want)
			}
			const warningTest = "TestVisibleStartupCacheWarningUnchanged"
			if !tests[warningTest] {
				t.Errorf("%s must be selected", warningTest)
			}
		})
	}
}
