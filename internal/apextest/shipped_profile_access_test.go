package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// accessReplay runs the classes of a capture and compares every named fact of
// each test method's message with the native row.
type accessReplay struct {
	fixture, namespace string
	facts              func(string) map[string]string
	// allowedOnly names the methods checked in one direction: Glade may not
	// refuse what the native org allowed.
	allowedOnly func(class, method string) bool
}

// refusesAllowed reports a native success or flag that got does not have.
func refusesAllowed(want, got string) bool {
	if len(want) == 6 && strings.Trim(want, "01") == "" {
		for i := range want {
			if want[i] == '1' && (i >= len(got) || got[i] != '1') {
				return true
			}
		}
		return false
	}
	return want == "ok" && got != "ok"
}

type accessKey struct{ api, class, method string }

func readAccessRows(t *testing.T, path string) (map[accessKey]string, []string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	rows, apis := map[accessKey]string{}, []string{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		cells := strings.SplitN(line, "\t", 4)
		if cells[1] == "" {
			continue
		}
		for _, api := range strings.Fields(cells[2]) {
			rows[accessKey{api, cells[0], cells[1]}] = strings.ReplaceAll(strings.TrimPrefix(cells[3], "Assertion Failed: "), `\n`, "\n")
			if !slices.Contains(apis, api) {
				apis = append(apis, api)
			}
		}
	}
	sort.Strings(apis)
	return rows, apis
}

func profileAccessProject(t *testing.T, base, namespace, api string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, "force-app"), os.DirFS(filepath.Join(base, "force-app"))); err != nil {
		t.Fatal(err)
	}
	classes, err := filepath.Glob(filepath.Join(root, "force-app/main/default/classes/*.cls"))
	if err != nil || len(classes) == 0 {
		t.Fatalf("no classes in %s: %v", base, err)
	}
	for _, path := range classes {
		writeFile(t, path+"-meta.xml", fmt.Sprintf(nullOrderMeta, api))
	}
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"namespace":%q,"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, namespace, api))
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	return root
}

func (r accessReplay) run(t *testing.T) {
	base := filepath.Join("testdata", "conformance", r.fixture)
	native, apis := readAccessRows(t, filepath.Join(base, "org.tsv"))
	gaps := map[string]bool{}
	if listed, err := os.ReadFile(filepath.Join(base, "gaps.tsv")); err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(listed)), "\n")[1:] {
			cells := strings.Split(line, "\t")
			for _, api := range strings.Fields(cells[3]) {
				gaps[strings.Join(append(cells[:3:3], api), "\t")] = true
			}
		}
	}
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			t.Parallel()
			root := profileAccessProject(t, base, r.namespace, api)
			compared, ran := 0, map[string]bool{}
			for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 4}).Suites {
				for _, result := range suite.Cases {
					message, ok := native[accessKey{api, result.ClassName, result.MethodName}]
					if !ok {
						continue // The capture could not create this user.
					}
					ran[result.ClassName+"."+result.MethodName] = true
					got := ""
					if result.Problem != nil {
						got = strings.TrimPrefix(result.Problem.Message, "Assertion Failed: ")
					}
					want, have := r.facts(message), r.facts(got)
					names := make([]string, 0, len(want))
					for name := range want {
						names = append(names, name)
					}
					sort.Strings(names)
					for _, name := range names {
						compared++
						gap := strings.Join([]string{result.ClassName, result.MethodName, name, api}, "\t")
						value, listed := have[name]
						if r.namespace != "" && len(want[name]) > 100 && strings.HasPrefix(value, want[name]) {
							value = want[name] // The class cuts the text, and the org's own prefix was longer.
						}
						if r.allowedOnly != nil && r.allowedOnly(result.ClassName, result.MethodName) {
							if refuses := refusesAllowed(want[name], value); refuses && !gaps[gap] {
								t.Errorf("GAP\t%s\tgot %.200s\twant %.200s", gap, value, want[name])
							} else if !refuses && gaps[gap] {
								t.Errorf("GAPCLOSED\t%s", gap)
							}
							continue
						}
						switch {
						case listed && value == want[name] && gaps[gap]:
							t.Errorf("GAPCLOSED\t%s", gap)
						case (!listed || value != want[name]) && !gaps[gap]:
							t.Errorf("GAP\t%s\tgot %.200s\twant %.200s", gap, value, want[name])
						}
					}
				}
			}
			for row := range native {
				if name := row.class + "." + row.method; row.api == api && !ran[name] {
					t.Errorf("%s has a row and did not run", name)
				}
			}
			if compared == 0 {
				t.Error("nothing compared")
			}
		})
	}
}

// entityAccessFacts names each operation of a SET or MDT message and splits its
// describe line into the object and field flags.
func entityAccessFacts(message string) map[string]string {
	facts := map[string]string{}
	for _, line := range strings.Split(message, "\n")[1:] {
		name, outcome, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		if name != "describe" {
			facts[name] = strings.TrimSpace(outcome)
			continue
		}
		cells := strings.Fields(outcome)
		facts["object"] = cells[0]
		for _, cell := range cells[1:] {
			field, flags, _ := strings.Cut(cell, "=")
			facts["field."+field] = flags
		}
	}
	return facts
}

// NATIVE custom_setting_access/org.tsv: customSettingAccesses and
// customMetadataTypeAccesses of a profile or an assigned permission set open
// the setting or type to read, all fields included, and nothing else, under
// every profile of the capture.
func TestCustomSettingAccessMatchesNative(t *testing.T) {
	accessReplay{fixture: "custom_setting_access", facts: entityAccessFacts}.run(t)
}

// NATIVE namespaced_profile_access/org.tsv istest 50.0, 62.0, 67.0, 68.0: the
// classes of the three captures above and below, and two for system mode and
// ungranted fields, in a project with a namespace. The access is the one of a
// project without a namespace; a message names a component with its prefix.
func TestNamespacedProfileAccessMatchesNative(t *testing.T) {
	accessReplay{fixture: "namespaced_profile_access", namespace: "myns", facts: namespacedAccessFacts}.run(t)
}

// namespacedAccessFacts splits a message by the class it comes from.
func namespacedAccessFacts(message string) map[string]string {
	kind, rest, _ := strings.Cut(message, "|")
	if kind != "SYS" {
		if kind == "FLD" || kind == "KEYS" || kind == "OV" || kind == "SET" || kind == "MDT" {
			return entityAccessFacts(message)
		}
		return shippedProfileFacts(message)
	}
	facts := map[string]string{}
	for _, line := range strings.Split(rest, "\n")[1:] {
		object, outcome, _ := strings.Cut(line, "=")
		facts[object] = outcome
	}
	return facts
}

// NATIVE deployed_profile_object_access/org.tsv: an object a deployed shipped
// profile lists gets the deployed permissions in place of the stock row, one it
// lists without read access has no row and no access, and one it does not list
// keeps the stock row.
func TestDeployedProfileObjectAccessMatchesNative(t *testing.T) {
	accessReplay{fixture: "deployed_profile_object_access", facts: entityAccessFacts}.run(t)
}

// NATIVE access_neighbors/org.tsv: the grant rules on User, Contract, Asset and
// Pricebook2 fields, the describes of thirteen standard objects under a custom
// and three shipped profiles, and the administrator's own describe.
func TestAccessNeighborsMatchNative(t *testing.T) {
	accessReplay{fixture: "access_neighbors", facts: entityAccessFacts}.run(t)
}

// shippedProfileFacts names the flags of each object (OBJ), the outcome of each
// operation on each object (DML), and the fields a profile describes unlike the
// Standard User (DIFF).
func shippedProfileFacts(message string) map[string]string {
	facts := map[string]string{}
	kind, rest, _ := strings.Cut(message, "|")
	switch kind {
	case "OBJ", "DML":
		_, body, _ := strings.Cut(rest, "|")
		lines := strings.Split(body, "\n")
		texts := map[byte]string{'.': "ok"}
		for _, line := range lines[1:] {
			if len(line) > 2 {
				texts[line[0]] = line[2:]
			}
		}
		for _, cell := range strings.Split(lines[0], ",") {
			object, codes, found := strings.Cut(cell, "=")
			if !found {
				continue
			}
			if kind == "OBJ" {
				facts[object] = codes
				continue
			}
			for i, operation := range []string{"insert", "insertUser", "update", "updateUser", "query", "queryUser", "delete", "deleteUser"} {
				if i < len(codes) {
					facts[object+"."+operation] = texts[codes[i]]
				}
			}
		}
	case "CF":
		return entityAccessFacts(message)
	case "DIFF":
		_, body, _ := strings.Cut(rest, "|")
		cells := strings.Fields(body)
		facts["fields"] = strings.Join(cells[min(2, len(cells)):], " ")
		if len(cells) > 1 {
			facts["count"] = cells[1]
		}
	case "SELF", "OFF":
		// Flag values first, then "outside", "inside" and "unsaved" lines.
		for i, line := range strings.Split(rest, "\n") {
			if i > 0 || kind == "OFF" {
				name, value, _ := strings.Cut(strings.TrimSpace(line), " ")
				facts[name] = value
				continue
			}
			for _, cell := range strings.Fields(line) {
				if name, value, found := strings.Cut(cell, "="); found {
					facts[name] = value
				}
			}
		}
	default:
		facts["message"] = message
	}
	return facts
}

// NATIVE shipped_profile_access/org.tsv: what a user of each shipped profile
// may do with the eight sales objects, some neighbours of them and an
// ungranted custom object, setting and event, and PfField an optional custom
// field on a standard object without and with a grant. PfObj m and PfDml m users carry
// the Marketing User flag, without which Campaign is read-only for everyone.
//
// The administrator, Standard User, Marketing User, Contract Manager and
// Solution Manager (0 to 4) match in full, apart from gaps.tsv. The other
// profiles keep earlier, wider defaults, so for them the test checks only that
// nothing the org allowed is refused.
func TestShippedProfileAccessMatchesNative(t *testing.T) {
	accessReplay{fixture: "shipped_profile_access", facts: shippedProfileFacts,
		allowedOnly: func(class, method string) bool {
			return (class == "PfObj" || class == "PfDml") && method[1:] > "04"
		}}.run(t)
}

// NATIVE shipped_profile_access/rows.tsv anonymous 50.0, 61.0, 62.0, 66.0-68.0:
// the seed holds every row of the shipped profiles' own sets for the sales
// objects a profile needs a row for, so a missing row means no access.
func TestShippedProfileObjectRowsMatchNative(t *testing.T) {
	data, err := os.ReadFile("testdata/conformance/shipped_profile_access/rows.tsv")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		cells := strings.Split(line, "\t")
		if !storage.PermissionableStandardObject(cells[1]) {
			t.Errorf("%s is not one of the captured sales objects", cells[1])
		}
		want[cells[0]+" "+cells[1]] = cells[2]
	}
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	profiles := map[storage.ID]string{}
	for id, set := range org.Objects["PermissionSet"].Records {
		if set.Fields["IsOwnedByProfile"].Boolean {
			profiles[id] = org.Objects["Profile"].Records[set.Fields["ProfileId"].ID].Fields["Name"].String
		}
	}
	got := map[string]string{}
	for _, row := range org.Objects["ObjectPermissions"].Records {
		profile, owned := profiles[row.Fields["ParentId"].ID]
		object := row.Fields["SobjectType"].String
		if !owned || !storage.PermissionableStandardObject(object) {
			continue
		}
		flags := ""
		for _, permission := range []string{"Read", "Create", "Edit", "Delete", "ViewAllRecords", "ModifyAllRecords"} {
			if row.Fields["Permissions"+permission].Boolean {
				flags += "1"
			} else {
				flags += "0"
			}
		}
		got[profile+" "+object] = flags
	}
	for key, flags := range want {
		if got[key] != flags {
			t.Errorf("%s = %q, native %s", key, got[key], flags)
		}
	}
	for key, flags := range got {
		if _, listed := want[key]; !listed {
			t.Errorf("%s = %s has no native row", key, flags)
		}
	}
}
