package vm

import (
	"errors"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestExecDatabaseInsertRejectsApexUserClassWithEmailHeaderOptions(t *testing.T) {
	program, err := CompileAnonymousWithOptions(`
User user = new User();
user.Username = 'apex-user@example.test';
user.Alias = 'apex';
user.Email = 'apex-user@example.test';
user.EmailEncodingKey = 'UTF-8';
user.LastName = 'Testing';
user.LanguageLocaleKey = 'en_US';
user.LocaleSidKey = 'en_US';
user.ProfileId = '00e000000000001';
user.TimeZoneSidKey = 'GMT';
List<User> users = new List<User>{user};

Database.DMLOptions opts = new Database.DMLOptions();
opts.EmailHeader.triggerUserEmail = false;
opts.EmailHeader.triggerOtherEmail = false;
Database.insert(users, opts);
`, CompileOptions{APIVersion: "62.0"})
	if err != nil {
		t.Fatal(err)
	}

	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "User")
	storage.EnsureStandardObject(&org, "Profile")
	org.Objects["Profile"].Records["00e000000000001"] = storage.Record{
		ID:     "00e000000000001",
		Object: "Profile",
		Fields: map[string]storage.Value{"Name": storage.StringValue("System Administrator")},
	}
	machine := New(nil)
	machine.SetOrg(&org)
	fields := make(map[string]Field)
	for _, name := range []string{
		"Username", "Alias", "Email", "EmailEncodingKey", "LastName",
		"LanguageLocaleKey", "LocaleSidKey", "ProfileId", "TimeZoneSidKey",
	} {
		fields[name] = Field{Name: name, Type: "String", Access: "public"}
	}
	if err := machine.RegisterClass(Class{Name: "User", Access: "public", Fields: fields}); err != nil {
		t.Fatal(err)
	}

	before := len(org.Objects["User"].Records)
	_, err = machine.Execute(program)
	if user := machine.Globals["user"]; !user.classInstance {
		t.Fatal("expected a project User instance")
	}
	if after := len(org.Objects["User"].Records); after != before {
		t.Errorf("User count after invalid insert = %d, want %d", after, before)
	}
	var runtimeErr *RuntimeError
	if !errors.As(err, &runtimeErr) || runtimeErr.Type != "UnsupportedFeature" ||
		!strings.Contains(runtimeErr.Message, "Database.DMLOptions.EmailHeader") {
		t.Fatalf("error = %v, want UnsupportedFeature for Database.DMLOptions.EmailHeader", err)
	}
}
