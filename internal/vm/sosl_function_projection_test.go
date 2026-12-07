package vm

import (
	"github.com/glade-sh/glade/internal/storage"
	"testing"
)

func TestSOQLFunctionAndPlainFieldProjection(t *testing.T) {
	program, err := CompileAnonymous(`
Account account = new Account(Name = 'Acme', AnnualRevenue = 100);
insert account;
List<Account> rows = [SELECT AnnualRevenue, FORMAT(AnnualRevenue) formattedRevenue FROM Account];
System.assertEquals(1, rows.size());
System.assertEquals('100.0', rows[0].get('formattedRevenue'));
`)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	org.Objects["Account"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Account", KeyPrefix: "001", Fields: map[string]storage.Field{"Name": {APIName: "Name", Type: storage.FieldString}, "AnnualRevenue": {APIName: "AnnualRevenue", Type: storage.FieldDecimal}}}, Records: map[storage.ID]storage.Record{}}
	machine := New(nil)
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestSOSLFunctionAndPlainFieldProjections(t *testing.T) {
	t.Run("format", TestExecSearchQueryProjectsReturningFormatAlias)
	t.Run("currency", TestExecSearchQueryProjectsReturningConvertCurrencyAlias)
	t.Run("label", TestExecSearchQueryProjectsReturningToLabelAlias)
}
