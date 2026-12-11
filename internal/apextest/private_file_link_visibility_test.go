package apextest

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestPrivateFileLinkVisibilityNativeConformance(t *testing.T) {
	const root = "testdata/native_conformance/private_file_link_visibility"
	publicAccount := map[string]string{"objects/Account/Account.object-meta.xml": `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><sharingModel>ReadWrite</sharingModel></CustomObject>`}
	viewerSource := filepath.Join(root, "PrivateFileLinkProbe.cls")
	t.Run("viewer", func(t *testing.T) { replayPrivateFileLinks(t, root, viewerSource, 6, publicAccount) })
	t.Run("record-shared-users", func(t *testing.T) {
		dir := filepath.Join(root, "record-shared-users")
		replayPrivateFileLinks(t, dir, filepath.Join(dir, "PrivateRecordVisibilityProbe.cls"), 2, publicAccount)
	})
	t.Run("private-internal-sharing", func(t *testing.T) {
		dir := filepath.Join(root, "private-internal-sharing")
		metadata := map[string]string{
			"objects/Account/Account.object-meta.xml": `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><sharingModel>Private</sharingModel></CustomObject>`,
			"objects/User/User.object-meta.xml":       readFixtureFile(t, filepath.Join(dir, "User.object-meta.xml")),
		}
		replayPrivateFileLinks(t, dir, viewerSource, 6, metadata)
		control := filepath.Join(dir, "control")
		t.Run("control", func(t *testing.T) {
			replayPrivateFileLinks(t, control, filepath.Join(control, "PrivateFileReadControl.cls"), 1, metadata)
		})
	})
}

func replayPrivateFileLinks(t *testing.T, dir, sourceFile string, methodCount int, metadata map[string]string) {
	t.Helper()
	rows, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	class := strings.TrimSuffix(filepath.Base(sourceFile), ".cls")
	source := readFixtureFile(t, sourceFile)
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			index := contentChildIndex(t, api, metadata, map[string]string{class: source})
			r := RunCasesContext(context.Background(), index, Options{SelectedClasses: []string{class}}, nil)
			cases := map[string]testreport.Case{}
			for _, suite := range r.Suites {
				for _, c := range suite.Cases {
					cases[c.MethodName] = c
				}
			}
			repeats := map[string]int{}
			for _, line := range strings.Split(strings.TrimSuffix(string(rows), "\n"), "\n")[1:] {
				row := strings.Split(line, "\t")
				if len(row) != 9 {
					t.Fatal("invalid file link receipt")
				}
				if row[1] != api {
					continue
				}
				method := row[0]
				repeats[method]++
				if row[2] != "Tooling runTestsSynchronous" || row[3] != strconv.Itoa(repeats[method]) || row[5] != "200" {
					t.Fatalf("%s: unexpected route, repetition or status", method)
				}
				var native struct {
					NumTestsRun int
					Failures    []struct{ Name, MethodName, Message string }
					Successes   []struct{ Name, MethodName string }
				}
				if err := json.Unmarshal([]byte(row[8]), &native); err != nil || native.NumTestsRun != 1 || len(native.Failures)+len(native.Successes) != 1 {
					t.Fatalf("%s: invalid test result: %v", method, err)
				}
				c, ok := cases[method]
				if !ok {
					t.Fatalf("missing Glade result for %s", method)
				}
				if len(native.Successes) == 1 {
					n := native.Successes[0]
					if n.Name != class || n.MethodName != method || c.Status != testreport.StatusPass {
						t.Errorf("%s: expected native success, got %v", method, c.Problem)
					}
					continue
				}
				n := native.Failures[0]
				if n.Name != class || n.MethodName != method || c.Status != testreport.StatusFail || c.Problem == nil {
					t.Errorf("%s: expected native %q, got %v", method, n.Message, c.Problem)
					continue
				}
				if got := c.Problem.Type + ": " + c.Problem.NativeResultMessage(); got != n.Message {
					t.Errorf("%s: Glade %q, native %q", method, got, n.Message)
				}
			}
			if len(cases) != methodCount || len(repeats) != len(cases) {
				t.Fatalf("expected %d distinct methods, got %d Glade and %d native", methodCount, len(cases), len(repeats))
			}
			for name, count := range repeats {
				if count != 2 {
					t.Errorf("%s has %d observations", name, count)
				}
			}
		})
	}
}
