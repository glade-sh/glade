package sema

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestRuntimeSourceBodyDiagnosticsBoundsUnrelatedWork(t *testing.T) {
	root := t.TempDir()
	index := typesys.Index{}
	var unrelated []typesys.MemberSymbol
	for i := range 256 {
		unrelated = append(unrelated, typesys.MemberSymbol{
			Kind: apexast.DeclarationField, Name: fmt.Sprintf("field%d", i), Type: "Integer",
		})
	}
	// These symbols have no executable bodies. A project-wide probe still
	// has to inspect every field to discover that on each reached file.
	for i := range 1024 {
		name := fmt.Sprintf("Unrelated%d", i)
		index.Types = append(index.Types, typesys.TypeSymbol{
			Kind: apexast.DeclarationClass, Name: name, File: filepath.Join(root, name+".cls"), Members: unrelated,
		})
	}
	for i := range 8192 {
		name := fmt.Sprintf("Reached%d", i)
		index.Types = append(index.Types, typesys.TypeSymbol{
			Kind: apexast.DeclarationClass, Name: name, File: filepath.Join(root, name+".cls"),
		})
		triggerName := fmt.Sprintf("UnreachedTrigger%d", i)
		index.Triggers = append(index.Triggers, typesys.TriggerSymbol{
			Name: triggerName, File: filepath.Join(root, triggerName+".trigger"), ObjectName: "Account",
		})
	}

	check := RuntimeSourceBodyDiagnostics(index, nil)
	// Exclude one-time analysis setup and exercise a different file per call.
	reached := index.Types[1024:]
	if got := check(reached[0].File); len(got) != 0 {
		t.Fatalf("unexpected diagnostics: %v", got)
	}
	const budget = time.Second
	start := time.Now()
	for _, typ := range reached[1:] {
		if got := check(typ.File); len(got) != 0 {
			t.Fatalf("%s: unexpected diagnostics: %v", typ.Name, got)
		}
	}
	if elapsed := time.Since(start); elapsed > budget {
		t.Fatalf("source checks took %s, budget %s", elapsed, budget)
	}
}
