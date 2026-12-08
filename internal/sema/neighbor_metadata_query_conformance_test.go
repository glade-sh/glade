package sema

import (
	"io"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestSOQLCustomEntityMissingColumnNativeConformance(t *testing.T) {
	const metadataObject = "G5ReedConfig__mdt"
	const customObject = "G5ReedRecord__c"
	const presentField = "G5ReedPresent__c"
	index := neighborFieldIndex()
	org := storage.NewOrgState()
	org.Metadata.PackageFieldsNarrow = true
	for _, object := range []string{metadataObject, customObject} {
		index.Objects = append(index.Objects, schema.Object{
			Name:   object,
			Fields: []schema.Field{{Name: presentField, Type: "Text"}},
		})
		org.Objects[object] = storage.ObjectState{Definition: storage.ObjectDefinition{
			APIName: object,
			Fields:  map[string]storage.Field{presentField: {APIName: presentField, Type: storage.FieldString}},
		}}
	}
	for _, row := range readNeighborFieldRows(t, "47") {
		variant := strings.Split(row[0], "_")[1]
		object := customObject
		if strings.HasPrefix(variant, "metadata-") {
			object = metadataObject
		}
		query := "SELECT " + neighborNamespacedField + " FROM " + object
		t.Run(variant+"/"+row[1], func(t *testing.T) {
			if strings.HasSuffix(variant, "-inline") {
				result := AnalyzeAnonymous(index, "System.debug(["+query+"]);", row[1])
				want, _, _ := strings.Cut(strings.TrimPrefix(row[5], "compile "), " at SOQL ")
				for _, diagnostic := range result.Diagnostics {
					message := diagnostic.Message + " " + diagnostic.NativeMessage
					if strings.Contains(message, want) && strings.Contains(message, "Row:1:Column:8 ") {
						return
					}
				}
				t.Fatalf("native %s; Glade diagnostics %#v", row[5], result.Diagnostics)
			}
			program, err := vm.CompileAnonymousWithOptions("Database.query('"+query+"');", vm.CompileOptions{APIVersion: row[1]})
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
