package apextest

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestPrepareToolingAnonymousSourceWritesOnlyDeclarations(t *testing.T) {
	var source strings.Builder
	source.WriteString("// " + strings.Repeat("prelude ", 512) + "\n")
	wantBytes := 0
	const declarations = 32
	for i := range declarations {
		declaration := fmt.Sprintf("class Transient%d {}", i)
		source.WriteString(declaration + "\n")
		wantBytes += len(declaration)
	}
	source.WriteString("System.debug('done');\n")

	prepared, err := PrepareToolingAnonymousSource(source.String(), typesys.Index{
		Project: typesys.ProjectInfo{SourceAPIVersion: "67.0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	root := prepared.Index.Project.Root
	t.Cleanup(prepared.Close)
	if len(prepared.Index.Types) != declarations {
		t.Fatalf("indexed %d declarations, want %d", len(prepared.Index.Types), declarations)
	}
	var gotBytes int64
	for _, typ := range prepared.Index.Types {
		info, err := os.Stat(typ.File)
		if err != nil {
			t.Fatal(err)
		}
		gotBytes += info.Size()
	}
	if gotBytes != int64(wantBytes) {
		t.Errorf("temporary declaration bytes = %d, want %d", gotBytes, wantBytes)
	}
	prepared.Close()
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("scratch directory exists after cleanup: %v", err)
	}
}

func TestToolingAnonymousDeclarationRuntimePositions(t *testing.T) {
	source := "// prelude\nclass Earlier {}\n\nclass Later {\n" +
		"public void fail() {\n    throw new IllegalArgumentException('bad');\n}\n}\n" +
		"try { new Later().fail(); } catch (Exception e) { System.debug(e.getStackTraceString()); }"
	prepared, err := PrepareToolingAnonymousSource(source, typesys.Index{
		Project: typesys.ProjectInfo{SourceAPIVersion: "67.0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer prepared.Close()

	// The compiled method uses fragment coordinates, while the stack frame
	// must report the corresponding line of the anonymous request.
	var methodSource string
	for _, class := range prepared.Runtime.Classes {
		if class.Name == "Later" {
			for _, method := range class.Methods {
				if method.Name == "fail" || method.Name == "Later.fail" {
					methodSource = method.Program.Source
					break
				}
			}
			break
		}
	}
	beforeThrow, _, found := strings.Cut(methodSource, "throw")
	if !found {
		t.Fatal("compiled Later.fail source does not contain the throw statement")
	}
	if got := strings.Count(beforeThrow, "\n") + 1; got != 3 {
		t.Fatalf("throw statement in compiled fragment is on line %d, want 3", got)
	}

	machine := vm.New(nil)
	if err := RegisterCompiledProjectRuntimeForRequest(machine, prepared.Runtime); err != nil {
		t.Fatal(err)
	}
	program, err := vm.CompileAnonymousWithOptions(prepared.Body, vm.CompileOptions{APIVersion: prepared.APIVersion})
	if err != nil {
		t.Fatal(err)
	}
	result, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	if log := strings.Join(result.Debug, "\n"); !strings.Contains(log, "Class.Later.fail: line 6,") {
		t.Fatalf("unexpected stack trace: %s", log)
	}
}

func TestToolingAnonymousDeclarationsDoNotCacheTransientRoots(t *testing.T) {
	index := typesys.Index{Project: typesys.ProjectInfo{SourceAPIVersion: "67.0"}}
	roots := make(map[string]bool)
	for range 3 {
		prepared, err := PrepareToolingAnonymousSource("class Transient {}", index)
		if err != nil {
			t.Fatal(err)
		}
		roots[prepared.Index.Project.Root] = true
		prepared.Close()
	}

	runtimeCacheRootMu.Lock()
	mapped := 0
	for _, root := range runtimeCacheRoots {
		if roots[root] {
			mapped++
		}
	}
	runtimeCacheRootMu.Unlock()
	if mapped != 0 {
		t.Fatalf("%d transient roots remain in the shared runtime cache after cleanup", mapped)
	}
}

func TestToolingAnonymousDeclarationValidationBudget(t *testing.T) {
	const (
		count  = 100_000
		width  = 36
		budget = 2 * time.Second
	)
	// Model a request under 4 MiB with one reserved identifier per type.
	// Validate the parsed declarations directly to measure diagnostic matching.
	parsed := apexast.File{
		Declarations: make([]apexast.Declaration, count),
		Diagnostics:  make([]diagnostic.Diagnostic, 0, count+2),
	}
	for i := range parsed.Declarations {
		start := diagnostic.Position{Offset: i * width, Line: i + 1, Column: 1}
		parsed.Declarations[i] = apexast.Declaration{
			Kind: apexast.DeclarationClass,
			Range: diagnostic.Range{
				Start: start,
				End:   diagnostic.Position{Offset: start.Offset + width - 1},
			},
		}
		parsed.Diagnostics = append(parsed.Diagnostics, diagnostic.Diagnostic{
			Code:  "APEXPARSE002",
			Range: &diagnostic.Range{Start: diagnostic.Position{Offset: start.Offset + 10}},
		})
	}

	// Put syntax diagnostics out of source order. The earlier declaration
	// should win even when its error is exactly at the end of its range.
	earlier := parsed.Declarations[count-2]
	later := parsed.Declarations[count-1]
	parsed.Diagnostics = append(parsed.Diagnostics,
		diagnostic.Diagnostic{Code: "APEXPARSE001", Range: &diagnostic.Range{Start: later.Range.Start}},
		diagnostic.Diagnostic{Code: "APEXPARSE001", Range: &diagnostic.Range{Start: earlier.Range.End}},
	)

	start := time.Now()
	_, err := anonymousTypeDeclarations(parsed, count*width, true)
	if elapsed := time.Since(start); elapsed > budget {
		t.Errorf("validating %d declarations took %s, budget %s", count, elapsed, budget)
	}
	var compileErr *AnonymousDeclarationCompileError
	if !errors.As(err, &compileErr) || compileErr.Position != earlier.Range.Start {
		t.Fatalf("expected a compile error at %v, got %v", earlier.Range.Start, err)
	}
}
