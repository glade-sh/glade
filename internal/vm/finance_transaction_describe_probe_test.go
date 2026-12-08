package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestFinanceTransactionDescribeProbe(t *testing.T) {
	const source = `
Map<String, Schema.SObjectField> fields = Schema.getGlobalDescribe().get('FinanceTransaction').getDescribe().fields.getMap();
Schema.DescribeFieldResult reference = fields.get('ReferenceEntityType').getDescribe();
Schema.DescribeFieldResult creation = fields.get('CreationMode').getDescribe();
System.assertEquals(true, reference.isCreateable());
System.assertEquals(false, reference.isUpdateable());
System.assertEquals(true, reference.isNillable());
System.assertEquals(false, reference.isRestrictedPicklist());
System.assertEquals(false, creation.isCreateable());
System.assertEquals(false, creation.isUpdateable());
System.assertEquals(false, creation.isNillable());
System.assertEquals(true, creation.isRestrictedPicklist());
for (Schema.DescribeFieldResult field : new List<Schema.DescribeFieldResult>{reference, creation}) {
    System.assertEquals(Schema.DisplayType.Picklist, field.getType());
    System.assertEquals(true, field.isAccessible());
    System.assertEquals(false, field.isDefaultedOnCreate());
    System.assertEquals(null, field.getDefaultValue());
    for (Schema.PicklistEntry entry : field.getPicklistValues()) {
        System.assertEquals(true, entry.isActive());
        System.assertEquals(false, entry.isDefaultValue());
        System.assertEquals(entry.getValue(), entry.getLabel());
    }
}
List<String> references = new List<String>();
for (Schema.PicklistEntry entry : reference.getPicklistValues()) references.add(entry.getValue());
System.assertEquals('Invoice|Invoice line|Invoice line tax|Sub invoice line|Sub invoice line tax|Credit memo|Credit memo line|Credit memo line tax|Credit memo line invoice application|Credit memo line invoice line application|Debit memo|Debit memo line|Debit memo line tax|Debit memo line credit memo application|Debit memo line credit memo line application|Debit memo line invoice application|Debit memo line invoice line application|Payment|Payment debit memo application|Payment debit memo line application|Payment invoice application|Payment invoice line application|Refund|Refund credit memo application|Refund credit memo line application|Refund payment application|Other', String.join(references, '|'));
List<String> modes = new List<String>();
for (Schema.PicklistEntry entry : creation.getPicklistValues()) modes.add(entry.getValue());
System.assertEquals('Salesforce|External', String.join(modes, '|'));
`
	for api := 50; api <= 68; api++ {
		if api == 62 || api == 67 {
			continue
		}
		t.Run(fmt.Sprint(api)+"/anonymous", func(t *testing.T) {
			runFinanceOrderProbe(t, api, source)
		})
		t.Run(fmt.Sprint(api)+"/saved", func(t *testing.T) {
			version := fmt.Sprintf("%d.0", api)
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: version, NoLocalMethods: true})
			if err != nil {
				t.Fatal(err)
			}
			machine := newFinanceOrderProbeVM(version)
			err = machine.RegisterClass(Class{Name: "FinanceDescribeProbe", APIVersion: version, Methods: map[string]Method{
				"run": {Name: "FinanceDescribeProbe.run", Access: "public", IsStatic: true, ReturnType: "void", Program: program},
			}})
			if err != nil {
				t.Fatal(err)
			}
			caller, err := CompileAnonymousWithOptions("FinanceDescribeProbe.run();", CompileOptions{APIVersion: version})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(caller); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func runFinanceOrderProbe(t *testing.T, api int, source string) {
	t.Helper()
	version := fmt.Sprintf("%d.0", api)
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: version})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := newFinanceOrderProbeVM(version).Execute(program); err != nil {
		t.Fatal(err)
	}
}

func newFinanceOrderProbeVM(version string) *VM {
	org := storage.NewOrgState()
	org.APIVersion = version
	storage.EnsureDeterministicPlatformData(&org)
	org.EnableLazyStandardSpread()
	machine := New(nil)
	machine.SetOrg(&org)
	return machine
}
