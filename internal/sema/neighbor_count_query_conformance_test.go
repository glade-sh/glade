package sema

import (
	"io"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestSOQLCountMissingProjectionNativeConformance(t *testing.T) {
	index := neighborFieldIndex()
	org := storage.NewOrgState()
	definition, _ := storage.StandardObjectDefinition("Account")
	org.Objects["Account"] = storage.ObjectState{Definition: definition}
	org.Metadata.PackageFieldsNarrow = true
	query := "SELECT COUNT(" + neighborNamespacedField + ") FROM Account"

	for _, row := range readNeighborFieldRows(t, "42") {
		variant := strings.Split(row[0], "_")[1]
		t.Run(variant+"/"+row[1], func(t *testing.T) {
			if variant == "aggregate-inline" {
				result := AnalyzeAnonymous(index, "System.debug(["+query+"]);", row[1])
				want, _, _ := strings.Cut(strings.TrimPrefix(row[5], "compile "), " at SOQL ")
				for _, diagnostic := range result.Diagnostics {
					message := diagnostic.Message + " " + diagnostic.NativeMessage
					if strings.Contains(message, want) && strings.Contains(message, "Row:1:Column:14 ") {
						return
					}
				}
				t.Fatalf("native %s; Glade diagnostics %#v", row[5], result.Diagnostics)
			}
			source := "Database.query('" + query + "');"
			program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: row[1]})
			if err != nil {
				t.Fatal(err)
			}
			machine := vm.New(io.Discard)
			machine.SetOrg(&org)
			_, err = machine.Execute(program)
			want := strings.TrimPrefix(row[5], "runtime ")
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("native %s; Glade error %v", row[5], err)
			}
		})
	}
}
