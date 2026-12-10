package apextest

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestApprovalLockPreferenceNativeConformance(t *testing.T) {
	const preferenceMessage = "Apex approval lock/unlock api preference not enabled."
	const enabledSettings = `<ApexSettings><enableApexApprovalLockUnlock>true</enableApexApprovalLockUnlock></ApexSettings>`
	const approvedPayload = "MUTATE_ROWS|update=true:NONE;delete=true:NONE;upsert=true:NONE;"
	helper, err := os.ReadFile("testdata/conformance/approval_lock_mutation/project/force-app/main/default/classes/ApprovalMutationCapture.cls")
	if err != nil {
		t.Fatal(err)
	}
	type outcome struct {
		status, message string
	}
	native := map[string]map[string]outcome{}
	for _, row := range readNativeTSV(t, "testdata/conformance/g2p_approval_lock_enabled/org.tsv") {
		api, method := row["api"], row["method"]
		if row["route"] != "@IsTest" {
			t.Fatalf("unexpected capture route %q", row["route"])
		}
		if native[api] == nil {
			native[api] = map[string]outcome{}
		}
		if _, duplicate := native[api][method]; duplicate {
			t.Fatalf("duplicate native row for API %s method %s", api, method)
		}
		native[api][method] = outcome{strings.ToLower(row["outcome"]), row["message"]}
	}
	// INT6 03/2995f8ba captured the disabled preference for Approval.lock(Account)
	// in the intervening source versions, including API 51.0.
	for minor := 50; minor <= 68; minor++ {
		api := fmt.Sprintf("%d.0", minor)
		baselineVersion := minor == 50 || minor == 62 || minor == 67 || minor == 68
		for _, enabled := range []bool{false, true} {
			// Track scheduled replays outside t.Run so subtest filters still work.
			want := native[api]
			if enabled {
				delete(native, api)
			}
			t.Run(fmt.Sprintf("%s/enabled=%t", api, enabled), func(t *testing.T) {
				root := t.TempDir()
				base := filepath.Join(root, "force-app/main/default")
				writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
				writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
				if enabled {
					writeFile(t, filepath.Join(base, "settings/Apex.settings-meta.xml"), enabledSettings)
				}
				meta := "<ApexClass><apiVersion>" + api + "</apiVersion><status>Active</status></ApexClass>"
				writeFile(t, filepath.Join(base, "classes/ApprovalMutationCapture.cls"), string(helper))
				writeFile(t, filepath.Join(base, "classes/ApprovalMutationCapture.cls-meta.xml"), meta)
				source := `
@IsTest private class ApprovalPreferenceProbe {
    @IsTest static void captureAdmin() {
        System.assert(false, 'MUTATE_ROWS|' + ApprovalMutationCapture.observe());
    }
    @IsTest static void probe() {
        System.debug('MUTATE_ROWS|' + ApprovalMutationCapture.observe());
    }
    @IsTest static void catchLock() {
        Account a = new Account(Name='Lock probe'); insert a;
        try { Approval.lock(a); }
        catch (Exception fault) { System.assert(false, 'Approval preference failures escape catch'); }
    }
`
				if !baselineVersion {
					// INT6 03/f0f7b866 and 08/3560e99d observed the overload with allOrNone.
					source += `
    @IsTest static void lockLead() {
        Lead l = new Lead(LastName='Lock probe', Company='Lock probe'); insert l;
        Approval.lock(l, false);
    }
    @IsTest static void lockContact() {
        Contact c = new Contact(LastName='Lock probe'); insert c;
        Approval.lock(c, false);
    }
`
				} else {
					source += `
    @IsTest static void unlockList() {
        Account a = new Account(Name='Unlock probe'); insert a;
        Approval.unlock(new List<Id>{a.Id}, false);
    }
    @IsTest static void checkLock() {
        Account a = new Account(Name='Lock state probe'); insert a;
        System.assertEquals(false, Approval.isLocked(a.Id));
    }
`
				}
				writeFile(t, filepath.Join(base, "classes/ApprovalPreferenceProbe.cls"), source+"}\n")
				writeFile(t, filepath.Join(base, "classes/ApprovalPreferenceProbe.cls-meta.xml"), meta)
				var debug []string
				opts := Options{SelectedClasses: []string{"ApprovalPreferenceProbe"}, NoDiskCache: true, Parallelism: 1}
				opts.debugSink = func(_, method string, lines []string) {
					if method == "probe" {
						debug = append(debug, lines...)
					}
				}
				report := Run(loadTestIndex(t, root), opts)
				observed := map[string]outcome{}
				count := 0
				for _, suite := range report.Suites {
					for _, row := range suite.Cases {
						count++
						if enabled {
							message := ""
							if row.Problem != nil {
								message = row.Problem.Type + ": " + row.Problem.NativeResultMessage()
							}
							observed[row.MethodName] = outcome{string(row.Status), message}
						}
						if enabled && row.MethodName != "captureAdmin" {
							if row.Status != testreport.StatusPass || row.Problem != nil {
								t.Errorf("%s: status %s, problem %+v", row.MethodName, row.Status, row.Problem)
							}
							continue
						}
						wantType, wantMessage := "System.UnexpectedException", preferenceMessage
						if enabled {
							wantType, wantMessage = "System.AssertException", "Assertion Failed: "+approvedPayload
						} else if row.MethodName == "checkLock" {
							wantType = "System.NoAccessException"
						}
						if row.Status != testreport.StatusFail || row.Problem == nil || row.Problem.Type != wantType || row.Problem.Message != wantMessage {
							t.Errorf("%s: status %s, problem %+v, want %s: %s", row.MethodName, row.Status, row.Problem, wantType, wantMessage)
						}
					}
				}
				if enabled && !maps.Equal(observed, want) {
					t.Errorf("enabled method outcomes = %v, want native %v", observed, want)
				}
				if count != 5 {
					t.Fatalf("observed %d methods, want 5", count)
				}
				if enabled && (len(debug) != 1 || debug[0] != approvedPayload) || !enabled && len(debug) != 0 {
					t.Errorf("probe debug = %v", debug)
				}
			})
		}
	}
	for api := range native {
		t.Errorf("enabled Approval.lock native rows at API %s have no replay", api)
	}
}
