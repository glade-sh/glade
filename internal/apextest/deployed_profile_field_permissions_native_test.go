package apextest

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

const deployedProfileFieldPermissionsFixture = "testdata/conformance/deployed_profile_field_permissions"

type deployedProfileFieldPermissionsRow struct {
	line          int
	id, api, body string
}

func readDeployedProfileFieldPermissionsRows(t *testing.T, id string) []deployedProfileFieldPermissionsRow {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(deployedProfileFieldPermissionsFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	var rows []deployedProfileFieldPermissionsRow
	for i, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")[1:] {
		cols := strings.Split(line, "\t")
		if len(cols) < 6 || !strings.EqualFold(cols[3], "true") {
			t.Fatalf("invalid native row %d", i+2)
		}
		if cols[0] == id {
			rows = append(rows, deployedProfileFieldPermissionsRow{line: i + 2, id: cols[0], api: cols[1], body: html.UnescapeString(cols[5])})
		}
	}
	if len(rows) != 3 {
		t.Fatalf("native %s rows = %d; want APIs 50.0, 62.0 and 68.0", id, len(rows))
	}
	return rows
}

// deployedProfileFieldPermissionsProject writes a project at api. profiles
// maps a profile file name to its body; with test set it also holds the
// captured runAs class.
func deployedProfileFieldPermissionsProject(t *testing.T, api string, profiles map[string]string, test bool) string {
	t.Helper()
	root := t.TempDir()
	base := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	for name, body := range profiles {
		writeFile(t, filepath.Join(base, "profiles", name+".profile-meta.xml"), body)
	}
	if test {
		source, err := os.ReadFile(filepath.Join(deployedProfileFieldPermissionsFixture, "source/classes/SynthDeployedProfileFlsTest.cls"))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(base, "classes/SynthDeployedProfileFlsTest.cls"), string(source))
		writeFile(t, filepath.Join(base, "classes/SynthDeployedProfileFlsTest.cls-meta.xml"), fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
	}
	return root
}

// capturedDeployedProfiles returns the three captured profile files.
func capturedDeployedProfiles(t *testing.T) map[string]string {
	t.Helper()
	profiles := map[string]string{}
	for _, name := range []string{"ContractManager", "MarketingProfile", "Standard"} {
		data, err := os.ReadFile(filepath.Join(deployedProfileFieldPermissionsFixture, "source/profiles", name+".profile-meta.xml"))
		if err != nil {
			t.Fatal(err)
		}
		profiles[name] = string(data)
	}
	return profiles
}

func deployedProfileFieldXML(field string, readable, editable bool) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<Profile xmlns="http://soap.sforce.com/2006/04/metadata">
    <fieldPermissions>
        <editable>%t</editable>
        <field>%s</field>
        <readable>%t</readable>
    </fieldPermissions>
</Profile>
`, editable, field, readable)
}

// deployedProfileFieldRowsProbe is the captured anonymous probe with its
// profile and field pairs replaced by wanted.
func deployedProfileFieldRowsProbe(t *testing.T, wanted map[string]string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(deployedProfileFieldPermissionsFixture, "source/synth_deployed_profile_fls.apex"))
	if err != nil {
		t.Fatal(err)
	}
	probe := string(data)
	if wanted == nil {
		return probe
	}
	const captured = `new Map<String, String>{'Contract Manager' => 'Account.Phone', 'Marketing User' => 'Contact.Title', 'Standard User' => 'Account.Fax'}`
	if !strings.Contains(probe, captured) {
		t.Fatal("captured probe no longer lists its profile and field pairs")
	}
	names := make([]string, 0, len(wanted))
	for name := range wanted {
		names = append(names, name)
	}
	sort.Strings(names)
	entries := make([]string, 0, len(names))
	for _, name := range names {
		entries = append(entries, fmt.Sprintf("'%s' => '%s'", name, wanted[name]))
	}
	return strings.Replace(probe, captured, "new Map<String, String>{"+strings.Join(entries, ", ")+"}", 1)
}

// runDeployedProfileFieldRows runs the anonymous probe against the project
// org, after reseed when set, and returns one cell per profile.
func runDeployedProfileFieldRows(t *testing.T, api string, profiles map[string]string, wanted map[string]string, reseed bool) map[string]string {
	t.Helper()
	root := deployedProfileFieldPermissionsProject(t, api, profiles, false)
	index := loadTestIndex(t, root)
	org := orgFromIndex(index)
	org.APIVersion = api
	if reseed {
		storage.EnsureDeterministicPlatformData(&org)
	}
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	program, err := vm.CompileAnonymousWithOptions(deployedProfileFieldRowsProbe(t, wanted), vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	result, err := runner.execute(program)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range result.Debug {
		if body, ok := strings.CutPrefix(line, "OBS "); ok {
			return deployedProfileFieldCells(t, body)
		}
	}
	t.Fatalf("probe printed no observation: %q", result.Debug)
	return nil
}

// deployedProfileFieldCells splits "profile|field|count|flags..." cells by
// profile.
func deployedProfileFieldCells(t *testing.T, body string) map[string]string {
	t.Helper()
	cells := map[string]string{}
	for _, cell := range strings.Split(body, ";") {
		name, _, ok := strings.Cut(cell, "|")
		if !ok {
			t.Fatalf("invalid cell %q", cell)
		}
		cells[name] = cell
	}
	return cells
}

// deployedSetCell is the native cell narrowed to the profile-owned set the
// deploy wrote. The capture org holds several sets per profile name; the
// others keep the seeded flags seed, so every native entry but the deployed
// one equals seed. A deploy that removes the row leaves no such entry.
func deployedSetCell(t *testing.T, native, seed string) string {
	t.Helper()
	parts := strings.Split(native, "|")
	seedParts := strings.Split(seed, "|")
	if len(parts) < 3 || len(seedParts) != 4 || seedParts[2] != "1" {
		t.Fatalf("native cell %q or seeded cell %q is not one set's row", native, seed)
	}
	var deployed []string
	for _, flags := range parts[3:] {
		if flags != seedParts[3] {
			deployed = append(deployed, flags)
		}
	}
	if parts[2] != fmt.Sprint(len(parts)-3) {
		t.Fatalf("native cell %q counts %s rows but lists %d", native, parts[2], len(parts)-3)
	}
	if len(deployed) > 1 {
		t.Fatalf("native cell %q has %d entries other than the seeded %s; want at most 1", native, len(deployed), seedParts[3])
	}
	return strings.Join(append([]string{parts[0], parts[1], fmt.Sprint(len(deployed))}, deployed...), "|")
}

var deployedProfileFieldCellOrder = []string{"Contract Manager", "Marketing User", "Standard User"}

// Before the deploy each probed profile-owned set holds one seeded row with
// flags 11, the value every other native set of the same profile lists.
func TestDeployedProfileFieldPermissionsSeedBeforeDeploy(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		cells := runDeployedProfileFieldRows(t, api, nil, nil, false)
		for _, name := range deployedProfileFieldCellOrder {
			field := map[string]string{"Contract Manager": "Account.Phone", "Marketing User": "Contact.Title", "Standard User": "Account.Fax"}[name]
			if want := name + "|" + field + "|1|11"; cells[name] != want {
				t.Errorf("API %s %s = %q; want %q", api, name, cells[name], want)
			}
		}
	}
}

// A deployed shipped profile's field permission replaces the seeded row of
// its profile-owned set: Contract Manager Account.Phone and Standard User
// Account.Fax deployed readable and not editable list 10, and Marketing User
// Contact.Title deployed neither readable nor editable lists no row.
func TestDeployedProfileFieldPermissionsRowsNative(t *testing.T) {
	profiles := capturedDeployedProfiles(t)
	for _, row := range readDeployedProfileFieldPermissionsRows(t, "deployed_profile_fls_rows") {
		row := row
		t.Run(row.api, func(t *testing.T) {
			body, ok := strings.CutPrefix(row.body, "OBS ")
			if !ok {
				t.Fatalf("native row %d has no observation", row.line)
			}
			native := deployedProfileFieldCells(t, body)
			seeded := runDeployedProfileFieldRows(t, row.api, nil, nil, false)
			got := runDeployedProfileFieldRows(t, row.api, profiles, nil, false)
			for _, name := range deployedProfileFieldCellOrder {
				citation := fmt.Sprintf("NATIVE deployed-profile-field-permissions internal/apextest/%s/org.tsv:%d anonymous %s", deployedProfileFieldPermissionsFixture, row.line, row.api)
				if want := deployedSetCell(t, native[name], seeded[name]); got[name] != want {
					t.Errorf("%s: %s = %q; want %q (native %q)", citation, name, got[name], want, native[name])
				}
			}
		})
	}
}

// The runner seeds the platform rows again after the deploy. The replaced
// flags and the removed row stay as the deploy left them.
func TestDeployedProfileFieldPermissionsSurviveReseed(t *testing.T) {
	profiles := capturedDeployedProfiles(t)
	want := map[string]string{
		"Contract Manager": "Contract Manager|Account.Phone|1|10",
		"Marketing User":   "Marketing User|Contact.Title|0",
		"Standard User":    "Standard User|Account.Fax|1|10",
	}
	for _, api := range []string{"50.0", "68.0"} {
		got := runDeployedProfileFieldRows(t, api, profiles, nil, true)
		for _, name := range deployedProfileFieldCellOrder {
			if got[name] != want[name] {
				t.Errorf("API %s after reseed %s = %q; want %q", api, name, got[name], want[name])
			}
		}
	}
}

func deployedProfileRunAsActual(t *testing.T, message string) map[string]string {
	t.Helper()
	_, actual, ok := strings.Cut(message, "Actual: ")
	if !ok {
		t.Fatalf("no Actual in %q", message)
	}
	cells := map[string]string{}
	for _, entry := range strings.Split(strings.TrimSpace(actual), ";") {
		name, flags, ok := strings.Cut(entry, "=")
		if !ok {
			t.Fatalf("invalid runAs entry %q", entry)
		}
		cells[name] = flags
	}
	return cells
}

// Under runAs a user of each deployed profile reads the deployed field-level
// security: Contract Manager Account.Phone 100, Marketing User Contact.Title
// 000 and Standard User Account.Fax 100.
func TestDeployedProfileFieldPermissionsRunAsNative(t *testing.T) {
	profiles := capturedDeployedProfiles(t)
	for _, row := range readDeployedProfileFieldPermissionsRows(t, "deployed_profile_fls_runas") {
		row := row
		t.Run(row.api, func(t *testing.T) {
			native := deployedProfileRunAsActual(t, row.body)
			root := deployedProfileFieldPermissionsProject(t, row.api, profiles, true)
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("probe did not report: %+v", run.Suites)
			}
			got := deployedProfileRunAsActual(t, run.Suites[0].Cases[0].Problem.Message)
			if len(native) != 3 {
				t.Fatalf("native runAs entries = %d; want 3", len(native))
			}
			for _, cell := range []string{"CM.Account.Phone", "MU.Contact.Title", "SU.Account.Fax"} {
				citation := fmt.Sprintf("NATIVE deployed-profile-field-permissions internal/apextest/%s/org.tsv:%d istest %s", deployedProfileFieldPermissionsFixture, row.line, row.api)
				if got[cell] != native[cell] {
					t.Errorf("%s: %s = %q; want %q", citation, cell, got[cell], native[cell])
				}
			}
		})
	}
}

// Shapes with no native row keep the behavior before this rule: the row the
// org held before the deploy keeps its flags for a System Administrator entry
// that is readable (MERGE-BASE PIN; only the neither-readable-nor-editable
// Admin entry is captured, standard_profile_field_reseed_edges) and for a
// field deployed editable but not readable; a profile the seed does not
// ship gets the deployed row, as on the merge base; and the first of two
// entries for one field wins.
func TestDeployedProfileFieldPermissionsUncapturedShapes(t *testing.T) {
	const api = "62.0"
	cases := []struct {
		name     string
		profiles map[string]string
		wanted   map[string]string
		want     string
		profile  string
	}{
		{
			name:     "system administrator",
			profiles: map[string]string{"Admin": deployedProfileFieldXML("Account.Phone", true, false)},
			wanted:   map[string]string{"System Administrator": "Account.Phone"},
			profile:  "System Administrator", want: "System Administrator|Account.Phone|1|11",
		},
		{
			name:     "editable not readable",
			profiles: map[string]string{"ContractManager": deployedProfileFieldXML("Account.Phone", false, true)},
			wanted:   map[string]string{"Contract Manager": "Account.Phone"},
			profile:  "Contract Manager", want: "Contract Manager|Account.Phone|1|11",
		},
		{
			name:     "unshipped profile not readable",
			profiles: map[string]string{"SynthDeployedCustom": deployedProfileFieldXML("Contact.Title", false, false)},
			wanted:   map[string]string{"SynthDeployedCustom": "Contact.Title"},
			profile:  "SynthDeployedCustom", want: "SynthDeployedCustom|Contact.Title|1|00",
		},
		{
			name: "first entry wins",
			profiles: map[string]string{"ContractManager": strings.Replace(deployedProfileFieldXML("Account.Phone", true, false), "</Profile>",
				"    <fieldPermissions>\n        <editable>false</editable>\n        <field>Account.Phone</field>\n        <readable>false</readable>\n    </fieldPermissions>\n</Profile>", 1)},
			wanted:  map[string]string{"Contract Manager": "Account.Phone"},
			profile: "Contract Manager", want: "Contract Manager|Account.Phone|1|10",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got := runDeployedProfileFieldRows(t, api, tc.profiles, tc.wanted, false)
			if got[tc.profile] != tc.want {
				t.Fatalf("%s = %q; want %q", tc.profile, got[tc.profile], tc.want)
			}
		})
	}
}
