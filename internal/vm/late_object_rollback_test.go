package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Id.getSObjectType installs an object by its key prefix, without a question
// about its name. After a rollback the org lacks the first object again, and
// with the second one it holds as many as before. In glade test an install
// starts no generation either. The VM must not take the first object for
// installed: naming it again puts it back.
//
// The second install has to come from a variable of type Id. Id.valueOf asks
// what the name Id means, and at such a question the VM notices the smaller
// org and drops what it kept. That way was always right, and a test of it
// alone passes without OrgState.Replace.
func TestRollbackForgetsAnObjectInstalledOnFirstUse(t *testing.T) {
	exec, test := (*storage.OrgState).EnableLazyStandardSpread, (*storage.OrgState).EnableStandardSpreadSource
	for _, c := range []struct {
		name, second string
		enable       func(*storage.OrgState)
	}{
		{"exec", "two", exec},
		{"test", "two", test},
		{"exec with a question before", "Id.valueOf('PREFIX2000000000001')", exec},
		{"test with a question before", "Id.valueOf('PREFIX2000000000001')", test},
	} {
		t.Run(c.name, func(t *testing.T) {
			// The verify mode asks afresh and so installs the object itself.
			defer SetTypeContextVerification(false)()
			org := storage.NewOrgState()
			c.enable(&org)
			var late []string
			for _, object := range storage.KnownStandardObjectNames() {
				prefix := storage.StandardKeyPrefix(object)
				if _, owed := storage.LazyStandardObjectName(&org, object); owed && len(prefix) == 3 && storage.StandardKeyPrefixOwner(prefix) == object && len(late) < 2 {
					late = append(late, object)
				}
			}
			if len(late) < 2 {
				t.Fatal("the org owes fewer than two objects")
			}
			machine := New(nil)
			machine.SetOrg(&org)
			if err := machine.RegisterClass(Class{Name: "Owner"}); err != nil { // Without classes a VM keeps no names.
				t.Fatal(err)
			}
			machine.FreezeClassLookup()
			const ask = `FIRST held = new FIRST();
System.assertEquals('FIRST', String.valueOf(held.getSObjectType()));
System.assertEquals('FIRST', held.getSObjectType().getDescribe().getName());
`
			source := `Id one = 'PREFIX1000000000001'; Id two = 'PREFIX2000000000001';
Savepoint start = Database.setSavepoint();
System.debug(one.getSObjectType());
if (true) { ` + ask + ` }
Database.rollback(start);
System.debug(` + c.second + `.getSObjectType());
if (true) { ` + ask + ` }`
			program, err := CompileAnonymous(strings.NewReplacer("FIRST", late[0], "SECOND", late[1],
				"PREFIX1", storage.StandardKeyPrefix(late[0]), "PREFIX2", storage.StandardKeyPrefix(late[1])).Replace(source))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
			for _, object := range late {
				if _, held := machine.Org.Objects[object]; !held {
					t.Errorf("the org lacks %s, which Apex has just used", object)
				}
			}
		})
	}
}
