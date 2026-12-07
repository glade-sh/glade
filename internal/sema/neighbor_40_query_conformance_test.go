package sema

import (
	"strings"
	"testing"
)

func TestInlineSOQLRelationshipDepthNativeConformance(t *testing.T) {
	index := neighborFieldIndex()
	depth5 := strings.Repeat("Parent.", 5) + neighborNamespacedField
	depth6 := "Parent." + depth5
	queries := map[string]string{

		"select5": "SELECT " + depth5 + " FROM Account",
		"select6": "SELECT " + depth6 + " FROM Account",
		"where5":  "SELECT Id FROM Account WHERE " + depth5 + " = null",
		"where6":  "SELECT Id FROM Account WHERE " + depth6 + " = null",
	}
	for _, row := range readNeighborFieldRows(t, "40") {
		variant := strings.Split(row[0], "_")[1]
		t.Run(variant+"/"+row[1], func(t *testing.T) {
			result := AnalyzeAnonymous(index, "System.debug(["+queries[variant]+"]);", row[1])
			want, location, ok := strings.Cut(strings.TrimPrefix(row[5], "compile "), " at SOQL ")
			if !ok {
				t.Fatalf("no native query position in %q", row[5])
			}
			column := strings.TrimPrefix(location, "1:")
			for _, diagnostic := range result.Diagnostics {
				message := diagnostic.Message + " " + diagnostic.NativeMessage
				if strings.Contains(message, want) && strings.Contains(message, "Row:1:Column:"+column+" ") {

					return
				}
			}
			t.Fatalf("native %s; Glade diagnostics %#v", row[5], result.Diagnostics)
		})
	}
}
