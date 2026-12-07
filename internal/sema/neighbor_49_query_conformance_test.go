package sema

import (
	"strings"
	"testing"
)

func TestInlineSOSLMissingFilterAndOrderFieldNativeConformance(t *testing.T) {
	index := neighborFieldIndex()
	const prefix = "FIND 'g5reed' IN ALL FIELDS RETURNING Account(Id "
	queries := map[string]string{

		"order-inline": prefix + "ORDER BY " + neighborNamespacedField + ")",
		"where-inline": prefix + "WHERE " + neighborNamespacedField + " = null)",
	}
	for _, row := range readNeighborFieldRows(t, "49") {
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
