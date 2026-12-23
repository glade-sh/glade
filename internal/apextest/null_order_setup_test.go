package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const nullOrderMeta = `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`

// nativeOutcomeLimit is below the length at which the org cut a message.
const nativeOutcomeLimit = 3500

var (
	nullOrderRecordID = regexp.MustCompile(`\b[0-9a-zA-Z]{15}(?:[A-Z0-5]{3})?\b`)
	nullOrderInternal = regexp.MustCompile(`Internal Salesforce Error: -?\d+-\d+ (\(-?\d+\) \(-?\d+\))`)
	nullOrderDigits   = regexp.MustCompile(`\d.*\d.*\d`)
)

func nullOrderOutcome(message string) string {
	message = strings.TrimPrefix(message, "Assertion Failed: ")
	message = nullOrderInternal.ReplaceAllString(message, "Internal Salesforce Error: N-N $1")
	message = nullOrderRecordID.ReplaceAllStringFunc(message, func(word string) string {
		if !nullOrderDigits.MatchString(word) {
			return word
		}
		return "<" + word[:3] + ">"
	})
	message = strings.TrimSpace(strings.ReplaceAll(message, "\n", "\\n"))
	if len(message) > nativeOutcomeLimit {
		message = message[:nativeOutcomeLimit]
	}
	return message
}

// checkNullOrderRows runs the captured classes of dir at each version and
// compares every method with its native row. gaps.tsv lists the methods
// Glade does not model yet, with the versions; a listed method that starts
// to match fails the test so the list stays true.
func checkNullOrderRows(t *testing.T, dir string, apis []string) {
	t.Helper()
	base := filepath.Join("testdata", "conformance", dir)
	type key struct{ api, class, method string }
	native := map[key]string{}
	rows, err := os.ReadFile(filepath.Join(base, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(rows)), "\n")[1:] {
		cells := strings.SplitN(line, "\t", 4)
		native[key{cells[0], cells[1], cells[2]}] = nullOrderOutcome(cells[3])
	}
	gaps := map[key]bool{}
	if listed, err := os.ReadFile(filepath.Join(base, "gaps.tsv")); err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(listed)), "\n")[1:] {
			cells := strings.Split(line, "\t")
			for _, api := range strings.Fields(cells[2]) {
				gaps[key{api, cells[0], cells[1]}] = true
			}
		}
	}
	classes, err := filepath.Glob(filepath.Join(base, "*.cls"))
	if err != nil || len(classes) == 0 {
		t.Fatalf("no classes in %s: %v", base, err)
	}
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			if metadata := filepath.Join(base, "force-app"); isDirectory(metadata) {
				if err := os.CopyFS(filepath.Join(root, "force-app"), os.DirFS(metadata)); err != nil {
					t.Fatal(err)
				}
			}
			for _, path := range classes {
				name := strings.TrimSuffix(filepath.Base(path), ".cls")
				// PayGroup starts at 66.0; the class does not compile below.
				if name == "L4Pay" && api < "66" {
					continue
				}
				source, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				target := filepath.Join(root, "force-app/main/default/classes", name+".cls")
				writeFile(t, target, string(source))
				writeFile(t, target+"-meta.xml", fmt.Sprintf(nullOrderMeta, api))
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			compared := map[key]bool{}
			for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 4}).Suites {
				for _, result := range suite.Cases {
					row := key{api, result.ClassName, result.MethodName}
					want, ok := native[row]
					if !ok {
						t.Errorf("%v has no native row", row)
						continue
					}
					compared[row] = true
					got := "Pass"
					if result.Problem != nil {
						got = nullOrderOutcome(result.Problem.Message)
						// Native prints the type of a thrown exception except on
						// an internal error.
						if typed := result.Problem.Type + ": " + got; strings.HasPrefix(want, result.Problem.Type+": ") {
							got = typed
						}
					}
					switch {
					case got == want && gaps[row]:
						t.Errorf("GAPCLOSED\t%s\t%s\t%s", row.class, row.method, api)
					case got != want && !gaps[row]:
						t.Errorf("GAP\t%s\t%s\t%s\ngot  %.300s\nwant %.300s", row.class, row.method, api, got, want)
					}
				}
			}
			for row := range native {
				if row.api == api && !compared[row] && !(row.class == "L4Pay" && api < "66") {
					t.Errorf("native row %v was not compared", row)
				}
			}
		})
	}
}

// NATIVE null_order_setup/org.tsv: records built with newSObject(null, true)
// and set to an explicit null, the inserts of FeedComment, OutgoingEmail,
// OutgoingEmailRelation, PayGroup and the other lookup owners.
func TestNullOrderSetupMatchesNative(t *testing.T) {
	checkNullOrderRows(t, "null_order_setup", conformanceAPIVersions())
}

// NATIVE describe_reference_targets/org.tsv: getReferenceTo and
// relationship facts of every reference field.
func TestDescribeReferenceTargetsMatchNative(t *testing.T) {
	checkNullOrderRows(t, "describe_reference_targets", conformanceAPIVersions())
}

// NATIVE permission_session_activation/org.tsv: a permission set or group
// that needs session activation grants nothing by assignment.
func TestPermissionSessionActivationMatchesNative(t *testing.T) {
	checkNullOrderRows(t, "permission_session_activation", conformanceAPIVersions())
}

// NATIVE null_order_shipment_groups/org.tsv: public groups in the org are
// visible to a test and serve as existing lookup parents of Shipment.
func TestShipmentLookupUsesDeployedGroups(t *testing.T) {
	checkNullOrderRows(t, "null_order_shipment_groups", []string{"67.0", "68.0"})
}

func isDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func conformanceAPIVersions() []string {
	var apis []string
	for version := 50; version <= 68; version++ {
		apis = append(apis, fmt.Sprintf("%d.0", version))
	}
	return apis
}
