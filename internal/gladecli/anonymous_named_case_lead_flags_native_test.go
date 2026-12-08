package gladecli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestR3G321NamedAdministratorRecordAccessNativeConformance(t *testing.T) {
	testNamedCaseLeadAccessFlags(t, "administrator_flags", "FirOracleAdministrator", true)
}

func TestR3G322NamedStandardSharingRecordAccessNativeConformance(t *testing.T) {
	testNamedCaseLeadAccessFlags(t, "standard_flags", "FirOracleStandard", false)
}

func testNamedCaseLeadAccessFlags(t *testing.T, fixture, subject string, promote bool) {
	t.Helper()
	const base = "testdata/conformance/anonymous_named_case_lead_access"
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(base, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	rows := readCriteriaTSV(t, filepath.Join(base, fixture, "org.tsv"))
	if len(rows) != 2 {
		t.Fatalf("expected two API observations, got %d", len(rows))
	}
	for _, row := range rows {
		api := row["api"]
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			db := filepath.Join(root, "state.sqlite")
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			for _, object := range []string{"Case", "Lead"} {
				file := object + ".object-meta.xml"
				writeTestFile(t, filepath.Join(root, "force-app/main/default/objects", object, file),
					read(filepath.Join("flags_sharing_models", file)))
			}
			runCriteriaExec(t, root, db, read("seed-flag-users.apex")+"\nSystem.debug('OBS|setup');")
			if promote {
				runCriteriaExec(t, root, db, read(filepath.Join(fixture, "promote.apex"))+"\nSystem.debug('OBS|setup');")
			}
			source := read(filepath.Join(fixture, "flags.anonymous.apex"))
			if !strings.Contains(source, subject) || !strings.Contains(source, "System.assert(false, 'ORACLE ' +") {
				t.Fatal("invalid named access fixture")
			}
			source = strings.Replace(source, "System.assert(false, 'ORACLE ' +", "System.debug('OBS|ORACLE ' +", 1)
			if got := runCriteriaExec(t, root, db, source); got != row["outcome"] {
				t.Errorf("Glade=%q native=%q", got, row["outcome"])
			}
		})
	}
}
