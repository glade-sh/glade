package apextest_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/typesys"
)

// packageReloadServer is a preview server whose project can declare packages
// while it runs, as glade dev vf reloads it.
type packageReloadServer struct {
	t       *testing.T
	root    string
	handler *server.Server
}

func newPackageReloadServer(t *testing.T, config string) *packageReloadServer {
	t.Helper()
	s := &packageReloadServer{t: t, root: t.TempDir()}
	meta := func(kind, body string) string {
		return `<` + kind + ` xmlns="http://soap.sforce.com/2006/04/metadata">` + body + `</` + kind + `>`
	}
	object := meta("CustomObject", "<label>O</label><pluralLabel>Os</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><enableSearch>true</enableSearch><sharingModel>ReadWrite</sharingModel>")
	text := func(name string) string {
		return meta("CustomField", "<fullName>"+name+"</fullName><label>L</label><type>Text</type><length>20</length>")
	}
	s.write("sfdx-project.json", `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	for path, body := range map[string]string{
		"Parent__c/Parent__c.object-meta.xml":                     object,
		"Child__c/Child__c.object-meta.xml":                       object,
		"Child__c/fields/Tag__c.field-meta.xml":                   text("Tag__c"),
		"Child__c/fields/Parent__c.field-meta.xml":                meta("CustomField", "<fullName>Parent__c</fullName><label>L</label><type>Lookup</type><referenceTo>Parent__c</referenceTo><relationshipName>Children</relationshipName><deleteConstraint>SetNull</deleteConstraint>"),
		"Child__c/validationRules/NotBad.validationRule-meta.xml": meta("ValidationRule", "<fullName>NotBad</fullName><active>true</active><errorConditionFormula>pkg__Tag__c = 'bad'</errorConditionFormula><errorMessage>bad tag</errorMessage>"),
		"Account/fields/Region__c.field-meta.xml":                 text("Region__c"),
	} {
		s.write("force-app/main/default/objects/"+path, body)
	}
	// Anonymous Apex reads the grants of the project.
	grants := ""
	for _, field := range []string{"Child__c.Tag__c", "Child__c.Parent__c", "Account.Region__c"} {
		grants += "<fieldPermissions><editable>true</editable><field>" + field + "</field><readable>true</readable></fieldPermissions>"
	}
	s.write("force-app/main/default/profiles/Admin.profile-meta.xml", meta("Profile", grants))
	s.config(config)
	source, index := s.load()
	org := apextest.OrgFromIndex(index)
	org.APIVersion = "62.0"
	s.handler = server.NewWithSource(&org, source)
	if err := s.handler.SetProjectIndex(index); err != nil {
		t.Fatal(err)
	}
	s.call(http.MethodPost, "/sobjects/Parent__c", `{"Name":"parent"}`)
	s.anonymous("insert new Child__c(Name='child', Tag__c='red', Parent__c=[SELECT Id FROM Parent__c].Id); insert new Account(Name='acct', Region__c='north');")
	return s
}

func (s *packageReloadServer) write(name, body string) {
	s.t.Helper()
	path := filepath.Join(s.root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		s.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		s.t.Fatal(err)
	}
}

func (s *packageReloadServer) config(packages string) {
	s.write("glade.yml", "project:\n  externalNamespaces: ["+packages+"]\n")
}

func (s *packageReloadServer) load() (server.SourceMetadata, typesys.Index) {
	s.t.Helper()
	p, err := project.Load(s.root)
	if err != nil {
		s.t.Fatal(err)
	}
	shape, err := schema.LoadProject(p)
	if err != nil {
		s.t.Fatal(err)
	}
	source, err := server.NewSourceMetadataFromProject(p)
	if err != nil {
		s.t.Fatal(err)
	}
	return source, typesys.Build(p, shape)
}

func (s *packageReloadServer) reload(packages string) {
	s.t.Helper()
	s.config(packages)
	source, index := s.load()
	machine, index, err := apextest.NewProjectRuntimeWithSourceSnapshot(index)
	if err != nil {
		s.t.Fatal(err)
	}
	if err := s.handler.ReloadProjectState(source, index, machine, nil); err != nil {
		s.t.Fatal(err)
	}
}

func (s *packageReloadServer) call(method, path, body string) string {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, "/services/data/v62.0"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	s.handler.ServeHTTP(rec, req)
	return fmt.Sprintf("%d %s", rec.Code, strings.TrimSpace(rec.Body.String()))
}

func (s *packageReloadServer) anonymous(code string) string {
	return s.call(http.MethodGet, "/tooling/executeAnonymous?anonymousBody="+url.QueryEscape(code), "")
}

var reloadRecordID = regexp.MustCompile(`\b[a-zA-Z0-9]{3}[0-9][a-zA-Z0-9]{11}(?:[A-Z0-9]{3})?\b`)

// answers asks for the project's own names under pkg__ in every way a request
// can: objects, fields and relationships, read, written and in a rule.
func (s *packageReloadServer) answers() map[string]string {
	query := func(text string) string { return s.call(http.MethodGet, "/query?q="+url.QueryEscape(text), "") }
	fail := func(code string) string {
		return s.anonymous("Object r; " + code + " throw new IllegalArgumentException('GOT ' + r);")
	}
	out := map[string]string{
		"object":         query("SELECT Name FROM pkg__Child__c"),
		"field":          query("SELECT pkg__Tag__c FROM Child__c WHERE pkg__Tag__c = 'red'"),
		"parent":         query("SELECT pkg__Parent__r.Name FROM Child__c"),
		"children":       query("SELECT (SELECT Name FROM pkg__Children__r) FROM Parent__c"),
		"standard field": query("SELECT Name, pkg__Region__c FROM Account"),
		"unknown prefix": query("SELECT Name, zzz__Nope__c FROM Account"),
		"get":            fail("SObject c = [SELECT Tag__c FROM Child__c LIMIT 1]; r = c.get('pkg__Tag__c');"),
		"put":            fail("SObject c = new Child__c(); c.put('pkg__Tag__c', 'x'); r = c.get('Tag__c');"),
		"getSObject":     fail("SObject c = [SELECT Parent__r.Name FROM Child__c LIMIT 1]; r = c.getSObject('pkg__Parent__r').get('Name');"),
		"dynamic":        fail("r = Database.query('SELECT Id FROM pkg__Child__c').size();"),
		"describe":       fail("r = Schema.describeSObjects(new List<String>{'pkg__Child__c'})[0].getName();"),
		"rule":           fail("Database.SaveResult saved = Database.insert(new Child__c(Name='rule', Tag__c='bad'), false); r = saved.isSuccess(); if (saved.isSuccess()) delete [SELECT Id FROM Child__c WHERE Name = 'rule'];"),
		"REST write":     s.call(http.MethodPost, "/sobjects/Child__c", `{"Name":"bad","pkg__Tag__c":"bad"}`),
	}
	for name, answer := range out {
		out[name] = reloadRecordID.ReplaceAllString(answer, "ID")
	}
	return out
}

func compareReloadAnswers(t *testing.T, step string, live, cold map[string]string) {
	t.Helper()
	for name, want := range cold {
		if live[name] != want {
			t.Errorf("%s, %s\n after the reload %.300s\n after a start   %.300s", step, name, live[name], want)
		}
	}
}

func TestReloadChangesDeclaredPackages(t *testing.T) {
	cold := map[string]map[string]string{}
	for _, packages := range []string{"", `"pkg"`} {
		cold[packages] = newPackageReloadServer(t, packages).answers()
	}
	for _, name := range []string{"object", "field", "parent", "children", "get", "put", "getSObject", "dynamic", "describe", "rule", "unknown prefix"} {
		if cold[""][name] == cold[`"pkg"`][name] {
			t.Errorf("%s does not tell a declared package from none: %.200s", name, cold[""][name])
		}
	}
	for _, order := range [][]string{{"", `"pkg"`, ""}, {`"pkg"`, "", `"pkg"`}} {
		live := newPackageReloadServer(t, order[0])
		compareReloadAnswers(t, "start with ["+order[0]+"]", live.answers(), cold[order[0]])
		for _, packages := range order[1:] {
			live.reload(packages)
			compareReloadAnswers(t, "reload to ["+packages+"]", live.answers(), cold[packages])
		}
	}
}

// A deploy takes classes, triggers and static resources, no objects. A class
// that names an object of the package is as near as it comes to adding one.
func TestDeployAfterReloadKeepsDeclaredPackages(t *testing.T) {
	deploy := func(s *packageReloadServer) map[string]string {
		made := s.call(http.MethodPost, "/tooling/sobjects/ApexClass", `{"Body":"public class Uses { public static Integer count() { return Database.query('SELECT Id FROM pkg__Child__c').size(); } public static SObject made() { return new pkg__Child__c(); } }"}`)
		out := s.answers()
		out["deploy"] = reloadRecordID.ReplaceAllString(made, "ID")
		out["deployed count"] = s.anonymous("throw new IllegalArgumentException('GOT ' + Uses.count());")
		out["deployed type"] = s.anonymous("throw new IllegalArgumentException('GOT ' + Uses.made().getSObjectType());")
		return out
	}
	cold := deploy(newPackageReloadServer(t, `"pkg"`))
	live := newPackageReloadServer(t, "")
	live.reload(`"pkg"`)
	compareReloadAnswers(t, "deploy after the reload", deploy(live), cold)
	if !strings.HasPrefix(cold["deploy"], "201 ") {
		t.Errorf("the class was not deployed: %s", cold["deploy"])
	}
}
