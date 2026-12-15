package gladecli

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// glade exec must apply the project org shape before it seeds platform data,
// as the test runner does, so shape-dependent administrator permissions are
// seeded. The profile_permissions_system_administrator subscriber-query
// anonymous row (API 68.0, Developer) records the native values.
func TestRunExecAdministratorPermissionInventoryNativeConformance(t *testing.T) {
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "profile_permissions_system_administrator", "subscriber-query")
	source, err := os.ReadFile(filepath.Join(fixture, "inventory.apex"))
	if err != nil {
		t.Fatal(err)
	}
	payload, err := os.ReadFile(filepath.Join(fixture, "inventory.json"))
	if err != nil {
		t.Fatal(err)
	}
	var native map[string]map[string]string
	if err := json.Unmarshal(payload, &native); err != nil || len(native) != 2 {
		t.Fatalf("invalid native inventory: %v", err)
	}
	const shapePermission = "PermissionsWorkCalibrationUser"
	for _, kind := range []string{"profile", "permset"} {
		if native[kind][shapePermission] != "true" {
			t.Fatalf("native %s inventory is missing the true %s row", kind, shapePermission)
		}
	}

	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	writeTestFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"edition":"Developer"}`)
	if err := os.MkdirAll(filepath.Join(root, "force-app", "main", "default", "classes"), 0o755); err != nil {
		t.Fatal(err)
	}

	// The reviewer's query, on its own.
	probe := `Id pid = UserInfo.getProfileId();
Profile p = Database.query('SELECT PermissionsWorkCalibrationUser FROM Profile WHERE Id = :pid');
System.assertEquals(true, p.get('PermissionsWorkCalibrationUser'));`
	var stdout, stderr bytes.Buffer
	if code := Run(context.Background(), []string{"exec", "--project", root, "--json", probe}, &stdout, &stderr); code != 0 {
		t.Errorf("exit %d\n%s\n%s", code, stdout.String(), stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := Run(context.Background(), []string{"exec", "--project", root, "--json", string(source)}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d\n%s\n%s", code, stdout.String(), stderr.String())
	}
	var envelope struct {
		Data struct {
			Debug []string `json:"debug"`
		} `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatalf("exec JSON: %v\n%s", err, stdout.String())
	}
	for kind, expected := range native {
		seenShapePermission := false
		for _, line := range envelope.Data.Debug {
			_, entry, ok := strings.Cut(line, "INV|"+kind+"|")
			if !ok {
				continue
			}
			field, value, _ := strings.Cut(entry, "|")
			want, known := expected[field]
			if !known {
				continue
			}
			seenShapePermission = seenShapePermission || field == shapePermission
			if value != want {
				t.Errorf("%s %s: native %q, Glade %q", kind, field, want, value)
			}
		}
		if !seenShapePermission {
			t.Errorf("exec debug output omitted %s.%s", kind, shapePermission)
		}
	}
}

// Replay the complete API 51 anonymous row with SQLite-backed orgs, including
// the legacy origin snapshot made after fixture field insertion.
func TestRunExecAdministratorPermissionInventorySQLiteNativeConformance(t *testing.T) {
	const api = "51.0"
	const field = "PermissionsManageProfilesAndPerms"
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "profile_permissions_system_administrator")
	source, err := os.ReadFile(filepath.Join(fixture, "run.apex"))
	if err != nil {
		t.Fatal(err)
	}
	capture, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	reader := csv.NewReader(bytes.NewReader(capture))
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var native []string
	for _, row := range rows[1:] {
		if row[0] == "prof" && row[1] == api && row[2] == "anonymous" && row[3] == "True" && row[4] == "True" {
			native = strings.Split(strings.ReplaceAll(row[5], "&#124;", "|"), ";")
			break
		}
	}
	if len(native) != 2 {
		t.Fatalf("expected two debug lines in the API %s capture, got %d", api, len(native))
	}

	newProject := func(t *testing.T) string {
		t.Helper()
		root := t.TempDir()
		writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"51.0"}`)
		writeTestFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"edition":"Developer","features":["PersonAccounts"],"settings":{"flowSettings":{"enableFlowDeployAsActiveEnabled":true}}}`)
		writeTestFile(t, filepath.Join(root, "force-app", ".gitkeep"), "")
		return root
	}
	replay := func(t *testing.T, root string, want []string, options ...string) {
		t.Helper()
		var stdout, stderr bytes.Buffer
		args := append([]string{"exec", "--project", root, "--json"}, options...)
		args = append(args, string(source))
		if code := Run(t.Context(), args, &stdout, &stderr); code != 0 {
			t.Fatalf("exec failed with code %d: %s", code, stderr.String())
		}
		var result struct {
			Debug []string `json:"debug"`
		}
		decodeCLIEnvelopeData(t, stdout.Bytes(), "exec", &result)
		if !slices.Equal(result.Debug, want) {
			t.Errorf("API %s debug output differs from expected\n got: %q\nwant: %q", api, result.Debug, want)
		}
	}

	t.Run("native", func(t *testing.T) {
		root := newProject(t)
		dbPath := filepath.Join(root, "org.sqlite")
		t.Run("project", func(t *testing.T) { replay(t, root, native) })
		t.Run("create", func(t *testing.T) { replay(t, root, native, "--db", dbPath) })

		db, err := sql.Open("sqlite", dbPath)
		if err != nil {
			t.Fatal(err)
		}
		const origin = "$.metadata.__glade_standard_configured_policy_fields"
		var configured string
		err = db.QueryRow(`SELECT json_extract(definition_json, ?) FROM object_definitions WHERE name = 'PermissionSet'`, origin).Scan(&configured)
		if err != nil {
			_ = db.Close()
			t.Fatal(err)
		}
		if slices.Contains(strings.Split(configured, ","), field) {
			t.Errorf("new database records the generated %s as a project field", field)
		}
		_, err = db.Exec(`UPDATE object_definitions SET definition_json = json_set(definition_json, ?, ?) WHERE name = 'PermissionSet'`, origin, field)
		closeErr := db.Close()
		if err != nil || closeErr != nil {
			t.Fatalf("set legacy field origin: %v, %v", err, closeErr)
		}

		t.Run("readonly", func(t *testing.T) { replay(t, root, native, "--db", "file:"+dbPath+"?mode=ro") })
		t.Run("dryrun", func(t *testing.T) { replay(t, root, native, "--db", dbPath, "--dry-run") })
		t.Run("writable", func(t *testing.T) { replay(t, root, native, "--db", dbPath) })
	})

	t.Run("project_field", func(t *testing.T) {
		root := newProject(t)
		dbPath := filepath.Join(root, "org.sqlite")
		writeTestFile(t, filepath.Join(root, "force-app", "main", "default", "objects", "PermissionSet", "fields", field+".field-meta.xml"), `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>`+field+`</fullName><type>Checkbox</type><defaultValue>false</defaultValue></CustomField>`)
		want := slices.Clone(native)
		modified := strings.Replace(want[1], "|count=264|", "|count=265|", 1)
		if modified == want[1] {
			t.Fatalf("API %s native PermissionSet field count changed", api)
		}
		want[1] = modified
		replay(t, root, want, "--db", dbPath)
		replay(t, root, want, "--db", dbPath)
	})
}
