package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// R5G2-15 exercises saved source and trigger DML at their captured API.
func TestFinanceOrderInsertProbe(t *testing.T) {
	const version = "67.0"
	for _, route := range []string{"saved", "trigger"} {
		t.Run(route, func(t *testing.T) {
			const body = `
for (String name : new List<String>{'Order', 'FinanceTransaction'}) {
    Datetime effective = System.now();
    for (String mode : new List<String>{'default', 'user', 'system', 'partial'}) {
        SObject row = Schema.getGlobalDescribe().get(name).newSObject(null, true);
        String fieldName;
        if (name == 'Order') {
            row.put('AccountId', accountId);
            row.put('Status', 'Draft');
            row.put('EffectiveDate', Date.today());
            fieldName = 'TotalAmount';
        } else {
            row.put('EffectiveDate', effective);
            row.put('TransactionDate', effective);
            row.put('ReferenceEntityType', 'Other');
            row.put('TotalAmountWithTax', 1);
            fieldName = 'CreationMode';
        }
        String message = 'Operation failed due to fields being inaccessible on Sobject ' + name +
            ', check errors on Exception or Result!  fieldNames: ' + fieldName;
        List<SObject> rows;
        if (mode == 'partial') {
            rows = new List<SObject>{new Contact(LastName='Probe contact'), row};
        } else if (name == 'Order') {
            rows = new List<Order>{new Order(AccountId=accountId, Status='Draft', EffectiveDate=Date.today()), (Order)row};
        } else {
            rows = new List<FinanceTransaction>{new FinanceTransaction(EffectiveDate=effective,
                TransactionDate=effective, ReferenceEntityType='Other', TotalAmountWithTax=1), (FinanceTransaction)row};
        }
        if (mode == 'partial') {
            List<Database.SaveResult> results = Database.insert(rows, false, AccessLevel.USER_MODE);
            System.assertEquals(true, results[0].isSuccess());
            System.assertEquals(false, results[1].isSuccess());
            System.assertEquals(1, results[1].getErrors().size());
            Database.Error failure = results[1].getErrors()[0];
            System.assertEquals(StatusCode.CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY, failure.getStatusCode());
            System.assertEquals(new List<String>{fieldName}, failure.getFields());
            System.assertEquals(message, failure.getMessage());
        } else {
            try {
                if (mode == 'system') insert as system rows;
                else if (mode == 'user') insert as user rows;
                else insert rows;
                System.assertEquals('system', mode);
                System.assertNotEquals(null, row.Id);
            } catch (DmlException failure) {
                System.assertNotEquals('system', mode, failure.getMessage());
                System.assertEquals(1, failure.getNumDml());
                System.assertEquals(0, failure.getDmlIndex(0));
                System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY', String.valueOf(failure.getDmlStatusCode(0)));
                System.assertEquals(new List<String>{fieldName}, failure.getDmlFieldNames(0));
                System.assertEquals(message, failure.getDmlMessage(0));
            }
        }
    }
}
`
			org := storage.NewOrgState()
			org.APIVersion = version
			org.EnableLazyStandardSpread()
			machine := New(nil)
			machine.SetOrg(&org)

			source := "Account account = new Account(Name='Probe account'); insert account;"
			if route == "saved" {
				program, err := CompileAnonymousWithOptions(body, CompileOptions{APIVersion: version, NoLocalMethods: true})
				if err != nil {
					t.Fatal(err)
				}
				err = machine.RegisterClass(Class{Name: "ProbeDefaults", Methods: map[string]Method{"run": {
					Name: "ProbeDefaults.run", APIVersion: version, IsStatic: true, ReturnType: "void", Access: "public",
					Params: []Param{{Name: "accountId", Type: "Id"}}, Program: program,
				}}})
				if err != nil {
					t.Fatal(err)
				}
				source += " ProbeDefaults.run(account.Id);"
			} else {
				program, err := CompileAnonymousWithOptions("Id accountId = Trigger.new[0].Id;\n"+body,
					CompileOptions{APIVersion: version, Trigger: true})
				if err != nil {
					t.Fatal(err)
				}
				err = machine.RegisterTrigger(Trigger{Name: "ProbeDefaults", Object: "Account",
					Operation: "insert", Timing: triggerTimingAfter, Program: program, APIVersion: version})
				if err != nil {
					t.Fatal(err)
				}
			}
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: version})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
