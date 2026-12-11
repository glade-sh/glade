package gladecli

import (
	"context"
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/dap"
)

func TestRunDAPLaunchUsesSelectedMethodSeeAllData(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
	class := filepath.Join(root, "force-app/main/default/classes/BackdateTest.cls")
	writeTestFile(t, class+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>65.0</apiVersion><status>Active</status></ApexClass>`)
	writeTestFile(t, class, `
@IsTest
private class BackdateTest {
  private static void backdateAccount() {
    Account row = new Account(Name = 'DAP backdate');
    insert row;
    Datetime backdated = Datetime.newInstanceGmt(2020, 1, 2, 3, 4, 5);
    Test.setCreatedDate(row.Id, backdated);
    System.assertEquals(backdated, [SELECT CreatedDate FROM Account WHERE Id = :row.Id].CreatedDate);
  }

  @IsTest
  static void isolated() {
    backdateAccount();
  }

  @IsTest(SeeAllData=true)
  static void seesOrgData() {
    backdateAccount();
  }
}
`)

	for _, test := range []struct {
		method     string
		wantStderr string
	}{
		{method: "isolated"},
		{method: "seesOrgData", wantStderr: "System.NoAccessException"},
	} {
		t.Run(test.method, func(t *testing.T) {
			stderr := runDAPLaunchForStderr(t, root, map[string]any{
				"source": test.method + "();", "className": "BackdateTest", "methodName": test.method,
			})
			if test.wantStderr == "" {
				if stderr != "" {
					t.Fatalf("DAP stderr = %q, want no error", stderr)
				}
			} else if !strings.Contains(stderr, test.wantStderr) {
				t.Fatalf("DAP stderr = %q, want %q", stderr, test.wantStderr)
			}
		})
	}
}

func runDAPLaunchForStderr(t *testing.T, root string, launch map[string]any) string {
	t.Helper()
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	defer inW.Close()
	defer outR.Close()
	done := make(chan error, 1)
	go func() {
		defer outW.Close()
		done <- runDAP(context.Background(), []string{"--project", root}, inR, outW)
	}()

	messages := make(chan map[string]any, 16)
	go readDAPMessages(t, outR, messages)
	writeDAPRequest(t, inW, dap.CommandInitialize, 1, nil)
	writeDAPRequest(t, inW, dap.CommandLaunch, 2, launch)
	writeDAPRequest(t, inW, dap.CommandConfigurationDone, 3, nil)
	stderr := waitForDAPTerminatedAndStderr(t, messages)
	_ = inW.Close()

	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(dapTestTimeout):
		t.Fatal("DAP server did not stop")
	}
	return stderr
}
