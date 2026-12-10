package gladecli

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/dap"
)

func TestDAPAnonymousPaymentConstructorAvailability(t *testing.T) {
	testDAPPaymentVersions(t, false)
}

func TestDAPNamedPaymentConstructorAvailability(t *testing.T) {
	testDAPPaymentVersions(t, true)
}

func testDAPPaymentVersions(t *testing.T, named bool) {
	t.Helper()
	t.Setenv("GLADE_HOME", t.TempDir())
	for _, tc := range []struct {
		file, constructor string
		added             int
	}{
		{"REVCAST", "AuthorizationReversalRequest.<init>(Double, String)", 51},
		{"POSTAUTH", "PostAuthorizationRequest.<init>(Double)", 54},
	} {
		name, ext := tc.file, ".apex"
		class := "G67T_" + tc.file
		if named {
			name, ext = class, ".cls"
		}
		source, err := os.ReadFile("../apextest/testdata/conformance/g2p_payment_adapter_neighbors/" + name + ext)
		if err != nil {
			t.Fatal(err)
		}
		for api := 50; api <= tc.added; api++ {
			t.Run(fmt.Sprintf("%s/API%d", name, api), func(t *testing.T) {
				root := t.TempDir()
				projectAPI := api
				launch := dap.LaunchRequest{Source: string(source)}
				if named {
					projectAPI = 67
					path := filepath.Join(root, "force-app/main/default/classes", name+ext)
					writeTestFile(t, path, string(source))
					writeTestFile(t, path+"-meta.xml", fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%d.0</apiVersion><status>Active</status></ApexClass>`, api))
					launch = dap.LaunchRequest{Source: "run();", ClassName: class, MethodName: "run"}
				}
				writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
					`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"%d.0"}`, projectAPI))
				want := ""
				if api < tc.added {
					want = fmt.Sprintf("Method not added until version %d.0: void commercepayments.%s", tc.added, tc.constructor)
				}
				for range 2 { // Cold and warm launches.
					checkPaymentLaunch(t, root, launch, want)
				}
			})
		}
	}
}

func checkPaymentLaunch(t *testing.T, root string, launch dap.LaunchRequest, want string) {
	t.Helper()
	err := handleDAPLaunch(t.Context(), dap.NewHandler(dap.Snapshot{}), launch, root, "", false)
	if (err == nil) != (want == "") || err != nil && err.Error() != want {
		t.Fatalf("launch %+v: got %v, want %q", launch, err, want)
	}
}
