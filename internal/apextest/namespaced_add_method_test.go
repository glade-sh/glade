package apextest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// The nested manifest models package ownership in a local workspace. The
// subscriber and the package each supply a global Parcel with the same signature.
func TestRunSourceParcelAddPart(t *testing.T) {
	const project = `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true},{"path":%q}]}`
	const provider = `{"namespace":"demo","sourceApiVersion":"67.0","packageDirectories":[{"path":"src"}]}`
	const source = `global class Parcel {
    global Integer calls = 0;
    global String handledBy;
    global void addPart(String label, Blob content, String optionalNote) {
        calls++;
        handledBy = '%s';
    }
}`
	const calls = `
        %[1]s parcel = new %[1]s();
        parcel.addPart('first', Blob.valueOf('bytes'), 'note');
        parcel.addPart('second', Blob.valueOf('bytes'), null);
        System.assertEquals(2, parcel.calls);
        System.assertEquals('%[2]s', parcel.handledBy);

        %[1]s secondParcel = new %[1]s();
        String note = null;
        secondParcel.addPart('typed', Blob.valueOf('bytes'), note);
        System.assertEquals(1, secondParcel.calls);
        System.assertEquals('%[2]s', secondParcel.handledBy);
`
	// Reverse lexical package precedence to exercise both source selections.
	for _, packageDir := range []string{"a-package", "z-package"} {
		t.Run(packageDir, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(project, packageDir))
			writeFile(t, filepath.Join(root, packageDir, "sfdx-project.json"), provider)
			localClasses := filepath.Join(root, "force-app", "main/default/classes")
			packageClasses := filepath.Join(root, packageDir, "src", "main/default/classes")
			writeFile(t, filepath.Join(packageClasses, "Parcel.cls"), fmt.Sprintf(source, "package"))
			writeFile(t, filepath.Join(localClasses, "Parcel.cls"), fmt.Sprintf(source, "subscriber"))

			packaged := fmt.Sprintf(calls, "demo.Parcel", "package")
			local := fmt.Sprintf(calls, "Parcel", "subscriber")
			writeFile(t, filepath.Join(localClasses, "ParcelTest.cls"), fmt.Sprintf(`@IsTest private class ParcelTest {
    @IsTest static void packagedCalls() { %s }
    @IsTest static void localCalls() { %s }
}`, packaged, local))
			index := loadTestIndex(t, root)
			t.Run("isTest", func(t *testing.T) {
				run := Run(index, Options{SelectedClasses: []string{"ParcelTest"}})
				if got := run.Summary(); got.Total != 2 || got.Passed != 2 {
					t.Fatalf("summary = %+v, problem = %s", got, firstRunProblem(run))
				}
			})
			t.Run("anonymous", func(t *testing.T) {
				machine := vm.New(nil)
				if err := RegisterProjectRuntimeForRequest(machine, index); err != nil {
					t.Fatal(err)
				}
				for _, body := range []string{packaged, local} {
					program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: "67.0"})
					if err != nil {
						t.Fatal(err)
					}
					if _, err := machine.Execute(program); err != nil {
						t.Fatal(err)
					}
				}
			})
		})
	}
}
