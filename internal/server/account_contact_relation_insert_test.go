package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestAccountContactRelationToolingExecuteAnonymous(t *testing.T) {
	root := filepath.Join("..", "apextest", "testdata", "conformance", "account_contact_relation_insert", "project")
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	s, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	storage.ApplyOrgShape(&org, []string{"ContactsToMultipleAccounts"})
	server := newLightningTestServer(t, &org, source)
	server.SetProjectIndex(typesys.Build(p, s))
	body := `Account parent = new Account(Name='Parent');
Account linked = new Account(Name='Linked');
insert new List<Account>{parent, linked};
Contact member = new Contact(LastName='Member', AccountId=parent.Id);
insert member;
System.assertEquals(true, [SELECT IsDirect FROM AccountContactRelation WHERE ContactId=:member.Id].IsDirect);
System.assertEquals('direct', [SELECT Description FROM Account WHERE Id=:parent.Id].Description);
System.assertEquals(null, [SELECT Description FROM Account WHERE Id=:linked.Id].Description);
insert new AccountContactRelation(ContactId=member.Id, AccountId=linked.Id);
System.assertEquals(false, [SELECT IsDirect FROM AccountContactRelation WHERE ContactId=:member.Id AND AccountId=:linked.Id].IsDirect);
System.assertEquals('indirect', [SELECT Description FROM Account WHERE Id=:linked.Id].Description);
System.assertEquals('direct', [SELECT Description FROM Account WHERE Id=:parent.Id].Description);`
	rec := httptest.NewRecorder()
	query := url.Values{"anonymousBody": {body}}
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v68.0/tooling/executeAnonymous?"+query.Encode(), nil))
	var outcome struct{ Compiled, Success bool }
	if err := json.Unmarshal(rec.Body.Bytes(), &outcome); err != nil || rec.Code != http.StatusOK || !outcome.Compiled || !outcome.Success {
		t.Fatalf("executeAnonymous: status=%d err=%v response=%s", rec.Code, err, rec.Body.String())
	}
}
