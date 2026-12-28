package apextest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// The same trigger runs for an anonymous insert. A failed insert must not
// leave a record in the transaction.
// NATIVE TriggerReadTest trigger_variable_access/org.tsv:2-9 istest 50.0, 62.0, 67.0, 68.0
func TestTriggerReceiverFromAnonymousInsert(t *testing.T) {
	inBothTiers(t, func(t *testing.T) {
		dir := filepath.Join("testdata", "conformance", "trigger_variable_access")
		f := newRouteRowsFixture(t, dir, "68.0")
		for _, tc := range []struct{ input, failure string }{
			{"qualified", "System.RuntimeError: Internal Salesforce Error"},
			{"field", "System.TypeException: Comparison arguments must be compatible types: TriggerRead, String"},
			{"write", "System.TypeException: Comparison arguments must be compatible types: String, TriggerRead"},
			{"plain", ""},
			{"method", ""},
		} {
			t.Run(tc.input, func(t *testing.T) {
				machine, release := f.rowMachine()
				defer release()
				run := func(source string) error {
					program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: f.api})
					if err != nil {
						t.Fatal(err)
					}
					_, err = machine.Execute(program)
					return err
				}
				err := run("insert new Account(Name='" + tc.input + "');")
				count := "1"
				if tc.failure != "" {
					count = "0"
					if err == nil || !strings.Contains(api68RuntimeErrorText(err), tc.failure) {
						t.Errorf("insert: %v, want %s", err, tc.failure)
					}
				} else if err != nil {
					t.Errorf("insert: %v", err)
				}
				if err := run("System.assertEquals(" + count + ", [SELECT COUNT() FROM Account WHERE Name = '" + tc.input + "']);"); err != nil {
					t.Error(err)
				}
			})
		}
	})
}

// Local control for following a field to a member of the referenced object.
func TestTriggerReceiverMemberPath(t *testing.T) {
	inBothTiers(t, func(t *testing.T) {
		root := t.TempDir()
		writeTriggerMethodsSource(t, root, "ChangeName.trigger", `trigger ChangeName on Contact (before insert) {
            Contact unused, row = Trigger.new[0];
            String name = this.row.LastName;
            this.row.Description = name.toUpperCase();
        }`, "66.0")
		writeTriggerMethodsSource(t, root, "ChangeNameTest.cls", `@IsTest private class ChangeNameTest {
            @IsTest static void check() {
                Contact row = new Contact(LastName='sample');
                insert row;
                System.assertEquals('SAMPLE', [SELECT Description FROM Contact WHERE Id = :row.Id].Description);
            }
        }`, "66.0")
		checkSingleMethodRun(t, root)
	})
}

// The same before-insert trigger must save the same fields for anonymous DML.
// NATIVE ShadowedFieldTest shadowed_names/org.tsv istest 50.0, 62.0, 67.0, 68.0
func TestTriggerShadowedReceiverFromAnonymousInsert(t *testing.T) {
	inBothTiers(t, func(t *testing.T) {
		f := newRouteRowsFixture(t, filepath.Join("testdata", "conformance", "shadowed_names"), "68.0")
		program, err := vm.CompileAnonymousWithOptions(`
			Account a = new Account(Name='same');
			insert a;
			Account saved = [SELECT Description, Phone, Site FROM Account WHERE Id = :a.Id];
			System.assertEquals('outer', saved.Description);
			System.assertEquals('inner', saved.Phone);
			System.assertEquals('outer', saved.Site);
		`, vm.CompileOptions{APIVersion: f.api})
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.machine().Execute(program); err != nil {
			t.Fatal(err)
		}
	})
}

// A longer path must start from the same outer binding as a direct read.
func TestTriggerShadowedReceiverMemberPath(t *testing.T) {
	inBothTiers(t, func(t *testing.T) {
		root := t.TempDir()
		writeTriggerMethodsSource(t, root, "ChangeName.trigger", `trigger ChangeName on Contact (before insert) {
			Contact row = Trigger.new[0];
			if (true) {
				Contact row = new Contact(LastName='inner');
				this.row.Description = this.row.LastName;
				Trigger.new[0].Phone = row.LastName;
			}
		}`, "66.0")
		writeTriggerMethodsSource(t, root, "ChangeNameTest.cls", `@IsTest private class ChangeNameTest {
			@IsTest static void check() {
				Contact row = new Contact(LastName='outer');
				insert row;
				Contact saved = [SELECT Description, Phone FROM Contact WHERE Id = :row.Id];
				System.assertEquals('outer', saved.Description);
				System.assertEquals('inner', saved.Phone);
			}
		}`, "66.0")
		checkSingleMethodRun(t, root)
	})
}
