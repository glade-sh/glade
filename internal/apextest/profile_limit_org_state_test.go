package apextest

import (
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const profileLimitSoloProbe = `@IsTest private class ProfileLimitSoloTest {
    @IsTest static void observe() {
        List<String> o = new List<String>();
        for (Profile p : [SELECT Name, UserLicense.Name FROM Profile ORDER BY Name LIMIT 1]) o.add(p.Name + '/' + p.UserLicense.Name);
        System.assert(false, 'PIN|' + JSON.serialize(o));
    }
}`

// Each fresh org returned the ordinary first Name for the first versions it
// ran and the bootstrap administrator for every later version, so the source
// API does not select the row. Glade returns the administrator at every API.
//
// NATIVE profile-limit-org-state profile_limit_org_state/org.tsv:14 istest 62.0
// NATIVE profile-limit-org-state profile_limit_org_state/org.tsv:19 istest 67.0
func TestProfileNameLimitFollowsOrgStateNotSourceAPI(t *testing.T) {
	const settled = `["System Administrator/Salesforce"]`
	const fresh = `["Analytics Cloud Integration User/Analytics Cloud Integration User"]`
	native := map[string]map[string]string{}
	for i, row := range readProfileOrderTSV(t, filepath.Join("testdata", "conformance", "profile_limit_org_state", "org.tsv")) {
		if i == 0 || row[3] != "solo" {
			continue
		}
		if native[row[2]] == nil {
			native[row[2]] = map[string]string{}
		}
		native[row[2]][row[0]] = row[4]
	}
	if len(native) != 3 {
		t.Fatalf("captured orgs = %d, want 3", len(native))
	}
	var apis []string
	for major := 50; major <= 68; major++ {
		apis = append(apis, strconv.Itoa(major)+".0")
	}
	for org, rows := range native {
		if len(rows) != len(apis) {
			t.Fatalf("org %s: captured APIs = %d, want %d", org, len(rows), len(apis))
		}
		changed := false
		for _, api := range apis {
			switch rows[api] {
			case settled:
				changed = true
			case fresh:
				if changed {
					t.Errorf("org %s: %s returned the fresh-org row after the settled one", org, api)
				}
			default:
				t.Errorf("org %s: %s unexpected row %s", org, api, rows[api])
			}
		}
		if rows["50.0"] != fresh || rows["62.0"] != settled || rows["67.0"] != settled || rows["68.0"] != settled {
			t.Errorf("org %s: rows %v", org, rows)
		}
	}
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			got := runProfileLimitSolo(t, api)
			if got != settled {
				t.Errorf("Glade = %s, want %s", got, settled)
			}
		})
	}
}

func runProfileLimitSolo(t *testing.T, api string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"edition":"Developer"}`)
	class := filepath.Join(root, "force-app", "main", "default", "classes", "ProfileLimitSoloTest.cls")
	writeFile(t, class, profileLimitSoloProbe)
	writeFile(t, class+"-meta.xml", `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"ProfileLimitSoloTest"}, NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
		t.Fatalf("no observation: %+v", run.Summary())
	}
	message := run.Suites[0].Cases[0].Problem.Message
	_, payload, ok := strings.Cut(message, "PIN|")
	if !ok || !json.Valid([]byte(payload)) {
		t.Fatalf("invalid observation: %s", message)
	}
	return payload
}
