package gladecli

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dap"
)

// The debugger's startup cache keeps the declared packages: a session restored
// from it reads or refuses a prefix as the session that wrote it, and a new
// declaration in glade.yml rebuilds it. TestOwnPrefixFromDiskCache checks the
// test cache.
func TestOwnPrefixFromDAPCache(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	const xmlns = ` xmlns="http://soap.sforce.com/2006/04/metadata">`
	const object = `<CustomObject` + xmlns + `<label>O</label><pluralLabel>Os</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`
	for path, data := range map[string]string{
		"Parent__c/Parent__c.object-meta.xml":      object,
		"Child__c/Child__c.object-meta.xml":        object,
		"Child__c/fields/Tag__c.field-meta.xml":    `<CustomField` + xmlns + `<fullName>Tag__c</fullName><label>L</label><type>Text</type><length>20</length></CustomField>`,
		"Child__c/fields/Parent__c.field-meta.xml": `<CustomField` + xmlns + `<fullName>Parent__c</fullName><label>L</label><type>Lookup</type><referenceTo>Parent__c</referenceTo><relationshipName>Children</relationshipName><deleteConstraint>SetNull</deleteConstraint></CustomField>`,
	} {
		writeTestFile(t, filepath.Join(root, "force-app/main/default/objects", path), data)
	}

	grant := func(field string) string {
		return "<fieldPermissions><field>Child__c." + field + "</field><readable>true</readable><editable>true</editable></fieldPermissions>"
	}
	writeTestFile(t, filepath.Join(root, "force-app/main/default/profiles/Admin.profile-meta.xml"), `<Profile`+xmlns+`<custom>false</custom>`+grant("Tag__c")+grant("Parent__c")+`<userLicense>Salesforce</userLicense></Profile>`)

	// Each probe prints its value or the message of its exception.
	probes := []struct{ name, expression, local string }{
		{"object", `Database.query('SELECT Id FROM pkg__Child__c').size()`, "1"},
		{"field", `Database.query('SELECT pkg__Tag__c FROM Child__c')[0].get('Tag__c')`, "red"},
		{"relationship", `Database.query('SELECT pkg__Parent__r.Name FROM Child__c').size()`, "1"},
		{"get", `[SELECT Tag__c FROM Child__c][0].get('pkg__Tag__c')`, "red"},
		{"plain", `Database.query('SELECT Tag__c FROM Child__c').size()`, "1"},
	}
	body := "Parent__c p = new Parent__c(Name='abc'); insert p; insert new Child__c(Name='abc', Parent__c=p.Id, Tag__c='red');\n"
	for _, probe := range probes {
		body += "try { Object v = " + probe.expression + "; System.debug('" + probe.name + ": ' + v); } catch (Exception e) { System.debug('" + probe.name + ": ' + e.getMessage()); }\n"
	}

	cachePath := filepath.Join(root, ".glade", "dap", "startup.json")
	launch := func(route string) []string {
		t.Helper()
		output, err := runDAPLaunchForTest(t, root, dap.LaunchRequest{AnonymousBody: body})
		if err != nil {
			t.Fatalf("%s: %v", route, err)
		}
		var answers []string
		for _, line := range output {
			if text, ok := strings.CutPrefix(line, "USER_DEBUG|"); ok {
				answers = append(answers, strings.TrimSpace(text))
			}
		}
		if len(answers) != len(probes) {
			t.Fatalf("%s: output %q", route, output)
		}
		return answers
	}
	for _, declared := range []bool{false, true} {
		name := "undeclared"
		var packages []string
		if declared {
			name, packages = "declared", []string{"pkg"}
			writeTestFile(t, filepath.Join(root, "glade.yml"), "project:\n  externalNamespaces: [\"pkg\"]\n")
			if cache, err := readVerifiedDAPCache(root); err != nil || cache != nil {
				t.Fatalf("the cache of the undeclared project is still used: %v", err)
			}
		}
		cold := launch(name + ", cold")
		for i, probe := range probes {
			local := cold[i] == probe.name+": "+probe.local
			if want := !declared || probe.name == "plain"; local != want || !want && !strings.Contains(cold[i], "pkg__") {
				t.Errorf("%s, cold: %q", name, cold[i])
			}
		}
		saved := readDAPCacheEntry(t, cachePath)
		org, _, _, index, err := loadDAPStartupStateWithIndex(context.Background(), root)
		if err != nil || index != nil {
			t.Fatalf("%s: cache hit = %t, err = %v", name, index == nil, err)
		}
		if got := org.Metadata.DeclaredPackages; !slices.Equal(got, packages) {
			t.Errorf("%s: restored declared packages = %q, want %q", name, got, packages)
		}
		if restored := launch(name + ", from cache"); !slices.Equal(restored, cold) {
			t.Errorf("%s, from cache:\n%s\ncold:\n%s", name, strings.Join(restored, "\n"), strings.Join(cold, "\n"))
		}
		if after := readDAPCacheEntry(t, cachePath); after.BuiltAt != saved.BuiltAt {
			t.Errorf("%s: the second launch rebuilt the cache", name)
		}
	}
}
