package apextest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestUserModeInsertRequiredNameExceptionVersionNativeConformance(t *testing.T) {
	const message = "Insert failed. First exception on row 2; first error: REQUIRED_FIELD_MISSING, Required fields are missing: [Name]: [Name]"
	for _, api := range []string{"50.0", "56.0", "57.0", "58.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			legacy := api == "50.0" || api == "56.0" || api == "57.0"
			wantType := "System.DmlException"
			if legacy {
				wantType = "System.SecurityException"
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			path := filepath.Join(root, "force-app/main/default/classes/UserModeRequiredNameProbe.cls")
			writeFile(t, path, fmt.Sprintf(`
@IsTest private class UserModeRequiredNameProbe {
    private static List<Account> records() {
        return new List<Account>{new Account(Name='first'),new Account(Name='second'),new Account()};
    }
    @IsTest static void capture() {
        Map<String,Object> observation = new Map<String,Object>();
        try { Database.insert(records(), true); }
        catch (DmlException fault) { observation.put('default', fault.getMessage()); }
        try { Database.insert(records(), true, AccessLevel.USER_MODE); }
        catch (DmlException fault) { observation.put('user', fault.getMessage()); }
        System.debug('OBS|' + JSON.serialize(observation));
    }
    @IsTest static void catchUserMode() {
        try {
            Database.insert(records(), true, AccessLevel.USER_MODE);
            System.assert(false, 'Expected an exception');
        } catch (Exception fault) {
            System.assertEquals('%s', fault.getTypeName());
            System.assertEquals('%s', fault.getMessage());
            System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name IN ('first','second')]);
        }
    }
    @IsTest static void partialUserMode() {
        List<Database.SaveResult> saved = Database.insert(records(), false, AccessLevel.USER_MODE);
        System.assert(saved[0].isSuccess());
        System.assert(saved[1].isSuccess());
        System.assertEquals(StatusCode.REQUIRED_FIELD_MISSING, saved[2].getErrors()[0].getStatusCode());
    }
}
`, wantType, message))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			var debug []string
			opts := Options{SelectedClasses: []string{"UserModeRequiredNameProbe"}, NoDiskCache: true, Parallelism: 1}
			opts.debugSink = func(_, method string, lines []string) {
				if method == "capture" {
					debug = append(debug, lines...)
				}
			}
			run := Run(loadTestIndex(t, root), opts)
			if legacy && len(debug) != 0 {
				t.Errorf("legacy insert emitted debug before the terminal exception: %v", debug)
			}
			if run.Summary().Total != 3 {
				t.Fatalf("expected three test methods, got %+v", run.Summary())
			}
			for _, suite := range run.Suites {
				for _, row := range suite.Cases {
					if legacy && row.MethodName == "capture" {
						if row.Status != testreport.StatusFail || row.Problem == nil || row.Problem.Type != wantType || row.Problem.Message != message {
							t.Errorf("%s: status %s, problem %+v", row.MethodName, row.Status, row.Problem)
						}
					} else if row.Status != testreport.StatusPass {
						t.Errorf("%s: status %s, problem %+v", row.MethodName, row.Status, row.Problem)
					}
				}
			}
		})
	}
}
