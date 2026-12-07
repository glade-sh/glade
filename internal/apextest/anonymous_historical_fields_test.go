package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestAnonymousHistoricalFieldGateUsesCapturedSource(t *testing.T) {
	const bad = "public class Historical { public static Id readField(AuthProvider provider) { return provider.FlowDefaultAccountId; } }"
	const good = "public class Historical { public static Id readField(AuthProvider provider) { return provider.Id                  ; } }"
	const caller = "public class Caller { public static Id readField() { return Historical.readField(null); } }"
	for _, tc := range []struct {
		name, captured, replacement, invocation, want string
	}{
		{"captured-invalid", bad, good, "Historical.readField(null);", "Variable does not exist: FlowDefaultAccountId"},
		{"captured-valid", good, bad, "Historical.readField(null);", ""},
		{"captured-dependency", bad, bad, "Caller.readField();", "Dependent class"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			historical := filepath.Join(root, "Historical.cls")
			dependent := filepath.Join(root, "Caller.cls")
			write := func(file, source string) {
				t.Helper()
				if err := os.WriteFile(file, []byte(source), 0600); err != nil {
					t.Fatal(err)
				}
			}
			write(historical, tc.captured)
			write(historical+"-meta.xml", "<ApexClass><apiVersion>61.0</apiVersion></ApexClass>")
			write(dependent, caller)
			index, artifacts := typesys.BuildWithArtifacts(project.Project{
				Root: root, SourceAPIVersion: "68.0", ApexFiles: []string{historical, dependent},
			}, schema.Schema{})
			if artifacts.SourceDigests == nil {
				t.Fatal("build did not capture source digests")
			}
			write(historical, tc.replacement)
			write(dependent, strings.Replace(caller, "Historical.readField(null)", "null", 1))
			err := CheckAnonymousProjectCompilation(vm.New(nil), index, &artifacts, tc.invocation, nil)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("captured valid source was rejected: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("gate error = %v, want %q", err, tc.want)
			}
		})
	}
}
