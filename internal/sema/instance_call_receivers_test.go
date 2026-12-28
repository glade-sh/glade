package sema

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// NATIVE QueryValue, QueryField, Account testdata/receiver_calls/org.tsv saved 50,62,67,68
func TestInstanceCallReceivers(t *testing.T) {
	for _, api := range []string{"50.0", "55.0", "62.0", "66.0", "67.0", "68.0"} {
		for _, tc := range []struct{ name, source, body string }{
			{"Options", `public class Options {
                public void pick(Account row) {}
                public static void pick(List<Account> rows) {}
                public void f(Options other) { other.pick([SELECT Id FROM Account LIMIT 1]); }
            }`, `Options other = new Options(); other.pick([SELECT Id FROM Account LIMIT 1]);`},
			{"Account", `public class Account {
                public Helper sink;
                public class Helper { public void addError(String s) {} }
                public void f(Account a) { a.sink?.addError('x'); }
            }`, `Account a = new Account(); a.sink?.addError('x');`},
		} {
			t.Run(tc.name+"/"+api, func(t *testing.T) {
				root := t.TempDir()
				path := filepath.Join(root, tc.name+".cls")
				writeSemaFile(t, path, tc.source)
				index := typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: []string{path}}, schema.Schema{})
				if index.HasErrors() {
					t.Fatal(index.Diagnostics)
				}
				if result := Analyze(index); result.HasErrors() {
					t.Errorf("saved: %+v", result.Diagnostics)
				}
				if result := AnalyzeAnonymous(index, tc.body, api); result.HasErrors() {
					t.Errorf("anonymous: %+v", result.Diagnostics)
				}
			})
		}
	}
}

// NATIVE testdata/receiver_calls/org.tsv:2-169 saved 50,62,67,68
func TestReceiverCallsNativeConformance(t *testing.T) {
	replaySavedCompileRows(t, "receiver_calls", 168)
}
