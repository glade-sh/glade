package server

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestSOAPApexContactInsertAssertionNativeConformance(t *testing.T) {
	const dir = "../apextest/testdata/conformance/"
	var fixture struct {
		FixtureSourcesByAPI map[string]map[string]string
		Rows                []struct {
			ID    string
			Cells []struct{ APIVersion, Route, Anonymous, NativeEnvelopeJSON string }
		}
	}
	data, err := os.ReadFile(dir + "email_field_case.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	counts := map[string][2]int{"B01": {3, 2}, "B02": {2, 2}, "B03": {5, 3}, "B04": {3, 3}, "B05": {2, 2}, "B06": {3, 3}}
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			for name, source := range fixture.FixtureSourcesByAPI[api] {
				writeServerTestFile(t, filepath.Join(root, "force-app", name), source)
			}
			const perm = "ProbeP7Access.permissionset-meta.xml"
			grant, err := os.ReadFile(dir + "email_field_case_capture_assignment/" + perm)
			if err != nil {
				t.Fatal(err)
			}
			writeServerTestFile(t, filepath.Join(root, "force-app/permissionsets", perm), string(grant))
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			s, err := schema.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			idx := typesys.Build(p, s)
			org := apextest.OrgFromIndex(idx)
			org.APIVersion = api
			org.StandardDuplicateRules = true
			p.Test.PermissionSets = []string{"ProbeP7Access"}
			if err := apextest.ApplyConfiguredTestPermissions(&org, p); err != nil {
				t.Fatal(err)
			}
			h := New(&org)
			defer h.Close()
			h.SetProjectIndex(idx)
			source, err := NewSourceMetadataFromProject(p)
			if err != nil {
				t.Fatal(err)
			}
			h.Source = source
			triggerIDs := make(map[string]string)
			for _, record := range source.ToolingOrg.Objects["ApexTrigger"].Records {
				triggerIDs[record.Fields["Name"].String] = storage.IDIdentityKey(record.ID).String()
			}
			replayed := make(map[string]bool)
			for _, row := range fixture.Rows {
				count, ok := counts[row.ID]
				if !ok {
					continue
				}
				for _, cell := range row.Cells {
					if cell.APIVersion != api || cell.Route != "anonymous" {
						continue
					}
					if replayed[row.ID] {
						t.Fatalf("duplicate native row %s", row.ID)
					}
					replayed[row.ID] = true
					t.Run(row.ID, func(t *testing.T) {
						var native struct {
							Payload struct {
								Data struct {
									Compiled, Success                                                         bool
									Logs, Line, Column, CompileProblem, ExceptionMessage, ExceptionStackTrace string
								}
							}
						}
						if err := json.Unmarshal([]byte(cell.NativeEnvelopeJSON), &native); err != nil {
							t.Fatal(err)
						}
						want := native.Payload.Data
						if !want.Compiled || want.Success || want.ExceptionStackTrace == "" ||
							strings.Count(want.Logs, "|CODE_UNIT_STARTED|") != count[0] ||
							strings.Count(want.Logs, "|CUMULATIVE_LIMIT_USAGE\n") != count[1] {
							t.Fatal("native result is missing the assertion, code units or governor scopes")
						}
						log, got := soapAnonymousDebugResult(t, h, api, "Debugonly", cell.Anonymous, strconv.FormatBool(want.Success))
						for field, value := range map[string]string{
							"line": want.Line, "column": want.Column, "compileProblem": want.CompileProblem,
							"exceptionMessage": want.ExceptionMessage, "exceptionStackTrace": want.ExceptionStackTrace,
						} {
							if got[field] != value {
								t.Errorf("SOAP %s differs from native", field)
							}
						}
						nativeLines := normalizeSOAPCodeUnitLog(t, want.Logs, nil)
						localLines := normalizeSOAPCodeUnitLog(t, log, triggerIDs)
						if !slices.Equal(localLines, nativeLines) {
							for i := 0; i < min(len(localLines), len(nativeLines)); i++ {
								if localLines[i] != nativeLines[i] {
									t.Errorf("SOAP log differs from native at normalized line %d (%s vs %s)", i+1, soapLogLineKind(localLines[i]), soapLogLineKind(nativeLines[i]))
									break
								}
							}
							t.Errorf("SOAP log entries or governor values differ from native (got %d lines, want %d)", len(localLines), len(nativeLines))
						}
					})
				}
			}
			if len(replayed) != len(counts) {
				t.Fatalf("replayed %d nested-log rows, want %d", len(replayed), len(counts))
			}
		})
	}
}

var soapLogTimestamp = regexp.MustCompile(`^\d{2}:\d{2}:\d{2}\.\d+ \(\d+\)\|`)
var soapLogTriggerStart = regexp.MustCompile(`^(event\|CODE_UNIT_STARTED\|\[EXTERNAL\]\|)(01q[[:alnum:]]{12})\|(\S+) on `)

func normalizeSOAPCodeUnitLog(t *testing.T, log string, triggerIDs map[string]string) []string {
	t.Helper()
	var lines []string
	for line := range strings.SplitSeq(log, "\n") {
		if line == "" {
			continue
		}
		line = soapLogTimestamp.ReplaceAllString(line, "event|")
		if strings.HasPrefix(line, "event|USER_INFO|") {
			// The local and captured executions use different users and time zones.
			fields := strings.Split(line, "|")
			if len(fields) != 7 {
				t.Fatal("malformed log USER_INFO")
			}
			line = strings.Join(fields[:3], "|")
		} else if trigger := soapLogTriggerStart.FindStringSubmatch(line); trigger != nil {
			if triggerIDs != nil && triggerIDs[trigger[3]] != trigger[2] {
				t.Errorf("trigger code unit ID differs from the Tooling catalog")
			}
			line = trigger[1] + "<trigger-id>|" + strings.TrimPrefix(line, trigger[1]+trigger[2]+"|")
		}
		lines = append(lines, line)
	}
	return lines
}

func soapLogLineKind(line string) string {
	line = strings.TrimPrefix(line, "event|")
	if kind, _, ok := strings.Cut(line, "|"); ok && !strings.Contains(kind, " ") {
		return kind
	}
	if label, _, ok := strings.Cut(line, ": "); ok && (strings.HasPrefix(label, "  Number of ") || strings.HasPrefix(label, "  Maximum ")) {
		return strings.TrimSpace(label)
	}
	return "text"
}
