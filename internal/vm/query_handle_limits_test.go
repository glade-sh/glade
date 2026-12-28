package vm

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil"
)

func TestQueryHandleLimits(t *testing.T) {
	const dir = "testdata/conformance/query_handles/"
	cases := map[string]string{}
	for _, row := range testutil.ReadCaptureTSV(t, dir+"cases.tsv")[1:] {
		cases[row[0]] = row[1]
	}
	rows := testutil.ReadCaptureTSV(t, dir+"org.tsv")[1:]
	if len(cases) == 0 || len(rows) != 6*len(cases) {
		t.Fatalf("got %d cases and %d observations", len(cases), len(rows))
	}
	for _, row := range rows {
		api, name, want := row[0], row[1], row[2]
		source := cases[name]
		for _, route := range []string{"interpreter", "bound"} {
			t.Run(strings.Join([]string{api, name, route}, "/"), func(t *testing.T) {
				org := testDataOrg()
				accounts := org.Objects["Account"]
				for i := 1; i <= 201; i++ {
					id := storage.ID(fmt.Sprintf("001%012d", i))
					accounts.PutRecord(id, storage.Record{Object: "Account", ID: id, Fields: map[string]storage.Value{"Name": storage.StringValue(fmt.Sprintf("GladeLoc%04d", i))}})
				}
				org.Objects["Account"] = accounts
				machine := New(nil)
				machine.SetOrg(&org)
				machine.SetLimitMode(LimitModeStrict)
				machine.SetTraceEnabled(false)
				body := source
				if route == "bound" {
					// The binder leaves dynamic queries with block locals to the
					// interpreter. Declare the unused loop index at method scope.
					body = strings.Replace(body, "for(Integer i=0;", "Integer i=0; while(", 1)
					body = strings.Replace(body, ";i++){", "){i++;", 1)
				}
				program, err := CompileAnonymousWithOptions(body, CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				if route == "interpreter" {
					_, err = machine.Execute(program)
				} else {
					if e := machine.RegisterClass(Class{Name: "PageReader"}); e != nil {
						t.Fatal(e)
					}
					machine.FreezeClassLookup()
					program.Source = body
					method := Method{Name: "PageReader.run", ClassName: "PageReader", IsStatic: true, APIVersion: api, Program: program}
					inClass(machine, method.ClassName, func() {
						machine.currentMethod = method
						var ran bool
						_, ran, err = machine.runBoundBody(&method, &Result{})
						if !ran {
							t.Fatalf("body did not run bound: %s %s", machine.boundBlocked(&method), machine.bindBody(&method).reason)
						}
					})
				}
				if err == nil || err.Error() != want {
					t.Fatalf("got %v, want %s", err, want)
				}
			})
		}
	}
}
