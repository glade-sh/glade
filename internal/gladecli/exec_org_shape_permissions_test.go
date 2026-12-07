package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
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
