package sema

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestGetterReturnReachabilityNativeRows(t *testing.T) {
	const dir = "testdata/getter_return_reachability"
	cases := readSemaFollowupRows(t, filepath.Join(dir, "cases.tsv"), 4)
	rows := readSemaFollowupRows(t, filepath.Join(dir, "org.tsv"), 7)
	if len(cases) != 55 || len(rows) != len(cases) {
		t.Fatalf("incomplete capture: %d cases, %d outcomes", len(cases), len(rows))
	}
	for i, row := range rows {
		name, api := row[0], row[1]
		t.Run(name+"/"+api, func(t *testing.T) {
			probe := cases[i]
			if probe[0] != name || probe[1] != api || probe[2] != "named" || row[2] != probe[2] {
				t.Fatalf("mismatched case %v and capture %v", probe, row)
			}
			src, err := os.ReadFile(filepath.Join(dir, probe[3]))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			class := filepath.Join(root, "ProbeGetter.cls")
			writeSemaFile(t, class, string(src))
			writeSemaFile(t, class+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "68.0", ApexFiles: []string{class}}, schema.Schema{})
			var errors []diagnostic.Diagnostic
			for _, d := range Analyze(index).Diagnostics {
				if d.Severity == diagnostic.Error {
					errors = append(errors, d)
				}
			}
			switch row[3] {
			case "accepted":
				if len(errors) != 0 {
					t.Fatalf("native accepted; Glade reported %v", errors)
				}
			case "rejected":
				if len(errors) != 1 || errors[0].NativeMessage != row[4] {
					t.Fatalf("native rejected with %q; Glade reported %+v", row[4], errors)
				}
				d := errors[0]
				if d.Range == nil {
					t.Fatalf("expected native position %s:%s, got no diagnostic range", row[5], row[6])
				}
				if pos := d.Range.Start; strconv.Itoa(pos.Line) != row[5] || strconv.Itoa(pos.Column) != row[6] {
					t.Fatalf("expected native position %s:%s, got %d:%d", row[5], row[6], pos.Line, pos.Column)
				}
				wantCode := "GLADESEMA019"
				if row[4] == "Unreachable statement" {
					wantCode = "GLADESEMA030"
				}
				if d.Code != wantCode {
					t.Fatalf("expected diagnostic code %s, got %s", wantCode, d.Code)
				}
			default:
				t.Fatalf("unknown native outcome %q", row[3])
			}
		})
	}
}

func TestLegacyGetterRejectsInvalidTrailingReturns(t *testing.T) {
	const dir = "testdata/getter_return_reachability"
	captured, err := os.ReadFile(filepath.Join(dir, "invalid_return", "ProbeGetter.cls"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, api, source, statement, nativeMessage string
	}{
		{
			name: "comment before return", api: "20.0",
			source:    strings.Replace(string(captured), "return Date.today();", "/* comment */ return Date.today();", 1),
			statement: "return Date.today();", nativeMessage: "Illegal conversion from Date to Boolean",
		},
		{
			name: "two returns on one line", api: "20.0",
			source:    "public class ProbeGetter { public Boolean ready { get { return false; return Date.today(); } } }",
			statement: "return Date.today();", nativeMessage: "Illegal conversion from Date to Boolean",
		},
		{
			name: "bare return on one line", api: "41.0",
			source:    "public class ProbeGetter { public Boolean ready { get { return false; return; } } }",
			statement: "return;", nativeMessage: "Missing return statement required return type: Boolean",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"ProbeGetter.cls": tc.source}, tc.api)
			var errors []diagnostic.Diagnostic
			for _, d := range result.Diagnostics {
				if d.Severity == diagnostic.Error {
					errors = append(errors, d)
				}
			}
			if len(errors) != 1 || errors[0].Code != "GLADESEMA019" || errors[0].NativeMessage != tc.nativeMessage {
				t.Fatalf("expected one return error %q, got %+v", tc.nativeMessage, errors)
			}
			wantStart := strings.Index(tc.source, tc.statement)
			if r := errors[0].Range; r == nil || r.Start.Offset != wantStart {
				t.Fatalf("expected diagnostic at the invalid return (offset %d), got %v", wantStart, r)
			}
		})
	}
}
