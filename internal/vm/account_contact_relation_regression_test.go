package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func newAccountContactRelationTestVM() *VM {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	storage.ApplyOrgShape(&org, []string{"ContactsToMultipleAccounts"})
	storage.EnsureStandardObject(&org, "AccountContactRelation")
	machine := New(nil)
	machine.SetOrg(&org)
	return machine
}

func execAccountContactRelationTest(t *testing.T, machine *VM, source string) {
	t.Helper()
	program, err := CompileAnonymous(source)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestGeneratedAccountContactRelationDMLLimits(t *testing.T) {
	machine := newAccountContactRelationTestVM()
	machine.SetLimitMode(LimitModeStrict)
	execAccountContactRelationTest(t, machine, `
		Account primary = new Account(Name = 'Primary');
		insert primary;
		for (Integer i = 1; i < 149; i++) {
			insert new Account(Name = 'Filler ' + i);
		}
		System.assertEquals(149, Limits.getDmlStatements());
		Contact member = new Contact(LastName = 'Member', AccountId = primary.Id);
		insert member;
		System.assertEquals(150, Limits.getDmlStatements());
		System.assertEquals(150, Limits.getDmlRows());
		System.assertEquals(1, [SELECT count() FROM AccountContactRelation WHERE ContactId = :member.Id]);
	`)
}

func TestGeneratedAccountContactRelationValidation(t *testing.T) {
	machine := newAccountContactRelationTestVM()
	object := machine.Org.Objects["AccountContactRelation"]
	object.Definition.ValidationRules = []storage.ValidationRule{{
		Name: "RequireIndirectRoles", Active: true,
		ErrorConditionFormula: "AND(ISNEW(), NOT(IsDirect), ISBLANK(Roles))",
		ErrorMessage:          "Supply roles on new indirect relationships.",
	}}
	machine.Org.Objects["AccountContactRelation"] = object
	execAccountContactRelationTest(t, machine, `
		Account primary = new Account(Name = 'Primary');
		Account other = new Account(Name = 'Other');
		insert new List<Account>{primary, other};
		Contact member = new Contact(LastName = 'Member', AccountId = primary.Id);
		insert member;
		AccountContactRelation direct = [
			SELECT IsDirect FROM AccountContactRelation WHERE ContactId = :member.Id
		];
		System.assertEquals(true, direct.IsDirect);
		Database.SaveResult indirect = Database.insert(
			new AccountContactRelation(AccountId = other.Id, ContactId = member.Id), false);
		System.assertEquals(false, indirect.isSuccess());
		System.assertEquals('FIELD_CUSTOM_VALIDATION_EXCEPTION', String.valueOf(indirect.getErrors()[0].getStatusCode()));
	`)
}

func TestGeneratedAccountContactRelationAfterSaveIDSequence(t *testing.T) {
	machine := newAccountContactRelationTestVM()
	execAccountContactRelationTest(t, machine, `
		insert new List<Account>{new Account(Name = 'Primary'), new Account(Name = 'Other')};
	`)
	var other storage.ID
	for id, row := range machine.Org.Objects["Account"].Records {
		if name, ok := row.GetField("Name"); ok && name.String == "Other" {
			other = id
		}
	}
	if other == "" {
		t.Fatal("missing Flow target account")
	}
	storage.EnsureStandardObject(machine.Org, "Contact")
	object := machine.Org.Objects["Contact"]
	object.Definition.FlowRules = []storage.FlowRule{{
		Name: "LinkOtherAccount", Active: true, TriggerType: "RecordAfterSave",
		RecordCreates: []storage.FlowRecordCreate{{
			Name: "CreateIndirectRelation", ObjectName: "AccountContactRelation",
			InputAssignments: []storage.WorkflowFieldUpdate{
				{Field: "AccountId", LiteralValue: string(other)},
				{Field: "ContactId", SourceField: "Id"},
			},
		}},
	}}
	machine.Org.Objects["Contact"] = object
	execAccountContactRelationTest(t, machine, `
		Account primary = [SELECT Id FROM Account WHERE Name = 'Primary'];
		Account other = [SELECT Id FROM Account WHERE Name = 'Other'];
		Contact member = new Contact(LastName = 'Member', AccountId = primary.Id);
		insert member;
		List<AccountContactRelation> links = [
			SELECT Id, AccountId, IsDirect FROM AccountContactRelation WHERE ContactId = :member.Id
		];
		System.assertEquals(2, links.size());
		System.assertNotEquals(links[0].Id, links[1].Id);
		for (AccountContactRelation link : links) {
			System.assertEquals(link.IsDirect ? primary.Id : other.Id, link.AccountId);
		}
	`)
}

func TestGeneratedAccountContactRelationTriggerErrorContactIndex(t *testing.T) {
	for _, timing := range []string{triggerTimingBefore, triggerTimingAfter} {
		t.Run(timing, func(t *testing.T) {
			machine := newAccountContactRelationTestVM()
			program, err := CompileAnonymous("throw new IllegalArgumentException('Rejected relationship');")
			if err != nil {
				t.Fatal(err)
			}
			if err := machine.RegisterTrigger(Trigger{
				Name: "RejectGeneratedRelation", Object: "AccountContactRelation", Timing: timing, Operation: "insert", Program: program,
			}); err != nil {
				t.Fatal(err)
			}
			execAccountContactRelationTest(t, machine, `
				Account primary = new Account(Name = 'Primary');
				insert primary;
				Boolean caught = false;
				try {
					insert new List<Contact>{
						new Contact(LastName = 'Private'),
						new Contact(LastName = 'Member', AccountId = primary.Id)
					};
				} catch (DmlException err) {
					caught = true;
					System.assertEquals(1, err.getNumDml());
					System.assertEquals(1, err.getDmlIndex(0));
					System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY', String.valueOf(err.getDmlStatusCode(0)));
					System.assert(err.getDmlMessage(0).contains('Rejected relationship'));
				}
				System.assert(caught);
				System.assertEquals(0, [SELECT count() FROM Contact]);
				System.assertEquals(0, [SELECT count() FROM AccountContactRelation]);
			`)
		})
	}
}
