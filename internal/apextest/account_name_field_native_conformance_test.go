package apextest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestAccountNameFieldNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "account_name_field", "AccountNameProbeTest")
}

func TestAccountOptionalNameFieldsNativeConformance(t *testing.T) {
	// Native Person Accounts scratch captures at API 50.0, 62.0 and 68.0.
	for _, shape := range []struct {
		name           string
		middle, suffix bool
		names          string
	}{
		{"default", false, false, "FirstName,LastName,Name"},
		{"middle", true, false, "FirstName,LastName,MiddleName,Name"},
		{"suffix", false, true, "FirstName,LastName,Name,Suffix"},
		{"both", true, true, "FirstName,LastName,MiddleName,Name,Suffix"},
	} {
		t.Run(shape.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
			writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), fmt.Sprintf(
				`{"edition":"Developer","features":["PersonAccounts"],"settings":{"nameSettings":{"enableMiddleName":%t,"enableNameSuffix":%t}}}`,
				shape.middle, shape.suffix,
			))
			index := loadTestIndex(t, root)
			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
			program, err := vm.CompileAnonymousWithOptions(fmt.Sprintf(`
Map<String,Schema.SObjectField> fields = Account.SObjectType.getDescribe().fields.getMap();
List<String> names = new List<String>();
for (Schema.SObjectField field : fields.values()) {
    Schema.DescribeFieldResult d = field.getDescribe();
    if (d.isNameField()) names.add(d.getName());
}
names.sort();
System.assertEquals('%s', String.join(names, ','));
System.assertEquals(%t, fields.containsKey('MiddleName'));
System.assertEquals(%t, fields.containsKey('Suffix'));
`, shape.names, shape.middle, shape.suffix), vm.CompileOptions{APIVersion: "62.0"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := runner.newMachine().Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
