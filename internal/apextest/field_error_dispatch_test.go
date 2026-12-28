package apextest

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

// NATIVE testdata/field_error_dispatch/org.tsv:2-21 saved 50,62,67,68
func TestFieldErrorDispatch(t *testing.T) {
	const dir = "testdata/field_error_dispatch/"
	table, err := os.ReadFile(dir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(table)), "\n")[1:]
	if len(rows) != 20 {
		t.Fatalf("got %d rows, want 20", len(rows))
	}
	for _, line := range rows {
		row := strings.Split(line, "\t")
		name, api, want := row[0], row[1], row[3]
		t.Run(name+"/"+api, func(t *testing.T) {
			classes := map[string]string{}
			for _, class := range []string{"Contact", name} {
				source, err := os.ReadFile(dir + class + ".cls")
				if err != nil {
					t.Fatal(err)
				}
				classes[class] = string(source)
			}
			if row[2] == "false" {
				result := sema.Analyze(flowRefsIndex(t, api, classes, nil))
				if !result.HasErrors() || len(result.Diagnostics) != 1 || name+": "+result.Diagnostics[0].Message != want {
					t.Fatalf("want %q, got %+v", want, result.Diagnostics)
				}
				return
			}
			body := fmt.Sprintf("System.assertEquals('%s', String.valueOf(%s.inspect()));", want, name)
			checkApexStatements(t, api, classes, nil, body)
		})
	}
}
