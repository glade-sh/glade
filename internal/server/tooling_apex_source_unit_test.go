package server

import (
	"net/http"
	"net/url"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestToolingClassCreateWithDuplicateSourceUnits(t *testing.T) {
	root := t.TempDir()
	p := project.Project{Root: root, SourceAPIVersion: "67.0"}
	for _, unit := range []string{"first", "second"} {
		class := filepath.Join(root, unit, "force-app", "classes", "UnitHelper.cls")
		writeServerTestFile(t, class, "public class UnitHelper {}")
		writeServerTestFile(t, filepath.Join(root, unit, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
		p.ApexFiles = append(p.ApexFiles, class)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	org := testOrg()
	s := &gatePageState{server: NewWithSource(&org, source)}
	defer s.server.Close()
	base := gateBase("67") + "tooling/"
	for _, tc := range []struct {
		body   string
		status int
	}{
		{"public class UnitSave { public static Integer value(){ return MissingUnitType.bad(); } }", http.StatusBadRequest},
		{"public class UnitSave { public static Integer value(){ return 42; } }", http.StatusCreated},
	} {
		response := s.send("POST", base+"sobjects/ApexClass", gateJSON(t, map[string]string{"Body": tc.body}), nil)
		if response.code != tc.status {
			t.Fatalf("save returned HTTP %d, want %d: %s", response.code, tc.status, response.raw)
		}
	}
	query := url.QueryEscape("System.assertEquals(42, UnitSave.value());")
	response := s.send("GET", base+"executeAnonymous?anonymousBody="+query, nil, nil)
	if response.code != http.StatusOK || gateObject(response.data)["success"] != true {
		t.Fatalf("executeAnonymous returned %d %s", response.code, response.raw)
	}
}
