package apextest_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Rule T2 in docs/api68/api68-query-proj-typeof-min-access.md. The
// order-preserving native rows (c11sharing_typeof_custom/org.tsv:16-60 and
// 64-76, restricted typeofAllowed at APIs 50.0-61.0 and 63.0-66.0) show the
// Minimum Access reader's Task row as What, WhatId, Id with What keys
// [Allowed__c, Id]. query_projection_typeof_key_order adds 62.0, 67.0 and
// 68.0 (docs/api68/api68-query-proj-serialized-key-order.md). Every other
// case pins the merge-base order.
func TestRestrictedTypeofProjectionOrder(t *testing.T) {
	const class = "C11Q5R68C1"
	const typeofQuery = "allowed+' END FROM Task WHERE Id=:tid WITH USER_MODE'"
	const directGrant = "insert as system new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=grants[0].Id);"
	const groupGrant = "PermissionSetGroup g=new PermissionSetGroup(DeveloperName='DootSecQ5Group',MasterLabel='DootSecQ5Group');insert as system g;" +
		"insert as system new PermissionSetGroupComponent(PermissionSetGroupId=g.Id,PermissionSetId=grants[0].Id);" +
		"insert as system new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetGroupId=g.Id);"
	type edit struct{ file, old, replacement string }
	source := func(old, replacement string) edit { return edit{"", old, replacement} }
	field := func(old, replacement string) edit { return edit{"field", old, replacement} }
	noGate := source("identityGate(r.Id,o);", "")
	for _, tc := range []struct {
		name, api, route string
		edits            []edit
		native           bool
	}{
		{name: "NATIVE c11sharing_typeof_custom/org.tsv:16 istest 50.0", api: "50.0", native: true},
		{name: "NATIVE c11sharing_typeof_custom/org.tsv:60 istest 61.0", api: "61.0", native: true},
		{name: "NATIVE c11sharing_typeof_custom/org.tsv:64 istest 63.0", api: "63.0", native: true},
		{name: "NATIVE c11sharing_typeof_custom/org.tsv:76 istest 66.0", api: "66.0", native: true},

		// c11sharing_typeof_custom/org.tsv:2, 6 and 10 list keys sorted. The
		// same single-grant reader keeps the order at these APIs in
		// query_projection_typeof_key_order.
		{name: "NATIVE serialized-key-order query_projection_typeof_key_order/org.tsv:4 istest 62.0", api: "62.0", native: true},
		{name: "NATIVE serialized-key-order query_projection_typeof_key_order/org.tsv:6 istest 67.0", api: "67.0", native: true},
		{name: "NATIVE serialized-key-order query_projection_typeof_key_order/org.tsv:7 istest 68.0", api: "68.0", native: true},

		{name: "Email", api: "66.0", edits: []edit{field("<length>40</length><type>Text</type>", "<type>Email</type>"), source("Allowed__c='allowed'", "Allowed__c='reader@example.test'")}},
		{name: "URL", api: "66.0", edits: []edit{field("<length>40</length><type>Text</type>", "<type>Url</type>"), source("Allowed__c='allowed'", "Allowed__c='https://example.test/'")}},
		{name: "unique Text", api: "66.0", edits: []edit{field("<type>Text</type>", "<type>Text</type><unique>true</unique>")}},
		{name: "external id Text", api: "66.0", edits: []edit{field("<type>Text</type>", "<type>Text</type><externalId>true</externalId>")}},
		{name: "EncryptedText", api: "66.0", edits: []edit{field("<length>40</length><type>Text</type>", "<length>40</length><maskChar>asterisk</maskChar><maskType>all</maskType><type>EncryptedText</type>")}},
		{name: "AutoNumber", api: "66.0", edits: []edit{field("<length>40</length><type>Text</type>", "<displayFormat>A-{0000}</displayFormat><type>AutoNumber</type>"), source("Allowed__c='allowed',", "")}},

		{name: "Standard User with a plain Text grant", api: "66.0", edits: []edit{source("Minimum Access - Salesforce", "Standard User")}},
		{name: "permission set group grant", api: "66.0", edits: []edit{source(directGrant, groupGrant), noGate}},
		{name: "profile-owned set beside a group grant", api: "66.0", edits: []edit{source(directGrant, groupGrant+
			"PermissionSet po=[SELECT Id FROM PermissionSet WHERE IsOwnedByProfile=true AND ProfileId=:ps[0].Id WITH SYSTEM_MODE LIMIT 1];"+
			"insert as system new ObjectPermissions(ParentId=po.Id,SobjectType='DootSecQ5B1031__c',PermissionsRead=true);"+
			"insert as system new FieldPermissions(ParentId=po.Id,SobjectType='DootSecQ5B1031__c',Field='DootSecQ5B1031__c.Allowed__c',PermissionsRead=true);"), noGate}},
		{name: "group aggregate set with its own field grant", api: "66.0", edits: []edit{source(directGrant, groupGrant+
			"PermissionSet agg=[SELECT Id FROM PermissionSet WHERE PermissionSetGroupId=:g.Id WITH SYSTEM_MODE];"+
			"insert as system new FieldPermissions(ParentId=agg.Id,SobjectType='DootSecQ5B1031__c',Field='DootSecQ5B1031__c.Allowed__c',PermissionsRead=true);"), noGate}},
		{name: "expired direct assignment beside a group grant", api: "66.0", edits: []edit{source(directGrant, groupGrant+
			"insert as system new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=grants[0].Id,ExpirationDate=System.now().addMinutes(-5));"), noGate}},
		{name: "target shared by another owner", api: "66.0", edits: []edit{source("Allowed__c='allowed',OwnerId=r.Id);insert as system a;",
			"Allowed__c='allowed',OwnerId=UserInfo.getUserId());insert as system a;"+
				"insert as system new DootSecQ5B1031__Share(ParentId=a.Id,UserOrGroupId=r.Id,AccessLevel='Read',RowCause='Manual');")}},

		{name: "String bind", api: "66.0", edits: []edit{source(typeofQuery, "allowed+' END FROM Task WHERE Id=:sid WITH USER_MODE'"), source("Id aid=a.Id,tid=t.Id;", "Id aid=a.Id,tid=t.Id;String sid=tid;")}},
		{name: "Task bind", api: "66.0", edits: []edit{source(typeofQuery, "allowed+' END FROM Task WHERE Id=:t WITH USER_MODE'")}},
		{name: "literal Id", api: "66.0", edits: []edit{source(typeofQuery, "allowed+' END FROM Task WHERE Id=\\''+tid+'\\' WITH USER_MODE'")}},

		{name: "same class helper", api: "66.0", route: "same class helper"},
		{name: "utility at same API", api: "66.0", route: "utility at same API"},
		{name: "utility at different API", api: "66.0", route: "utility at different API"},
		{name: "API 61.0 utility from a 61.0 entry", api: "61.0", route: "utility at same API"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := stageC11TypeofProject(t, tc.api)
			path := filepath.Join(root, "packet/classes", class+".cls")
			fields, err := filepath.Glob(filepath.Join(root, "packet/objects/*/fields/Allowed__c.field-meta.xml"))
			if err != nil || len(fields) != 1 {
				t.Fatalf("expected one custom field: %v, %v", fields, err)
			}
			for _, e := range tc.edits {
				target := path
				if e.file == "field" {
					target = fields[0]
				}
				replaceProjectionTestSource(t, target, e.old, e.replacement)
			}
			moveProjectionToHelper(t, path, class, "typeofAllowed", tc.route)
			raw := runProjectionScopeTest(t, root, class, "typeofAllowed", "c11.Q5.restricted.api68|Q5.typeofAllowed")
			assertTypeofOrder(t, raw, "Allowed__c", tc.native)
		})
	}
}

// The soql_security_q5_c14 reader has the same shape as the c11 restricted
// arm: Minimum Access, one direct grant with EditTask, a private target and
// a without sharing test method. Its committed rows list keys sorted, so the
// order comes from the single-grant reader rows at the same APIs.
func TestSecurityQ5TypeofProjectionOrder(t *testing.T) {
	for _, tc := range []struct{ name, api string }{
		{"NATIVE serialized-key-order query_projection_typeof_key_order/org.tsv:2 istest 50.0", "50.0"},
		{"NATIVE serialized-key-order query_projection_typeof_key_order/org.tsv:4 istest 62.0", "62.0"},
		{"NATIVE serialized-key-order query_projection_typeof_key_order/org.tsv:6 istest 67.0", "67.0"},
		{"NATIVE serialized-key-order query_projection_typeof_key_order/org.tsv:7 istest 68.0", "68.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project := filepath.Join("testdata", "conformance", "soql_security_q5_c14", "project")
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(project)); err != nil {
				t.Fatal(err)
			}
			for _, rel := range []string{"sfdx-project.json", "force-app/main/default/classes/DootSoqlQ5TestB1031.cls-meta.xml"} {
				path := filepath.Join(root, rel)
				c12WriteFile(t, path, []byte(strings.ReplaceAll(string(c12Read(t, path)), "62.0", tc.api)))
			}
			raw := runProjectionScopeTest(t, root, "DootSoqlQ5TestB1031", "typeofAllowed", "Q5.typeofAllowed")
			assertTypeofOrder(t, raw, "Allowed__c", true)
		})
	}
}

// stageC11TypeofProject copies the c11 project with the classes and project
// pinned to api.
func stageC11TypeofProject(t *testing.T, api string) string {
	t.Helper()
	project := filepath.Join("testdata", "conformance", "c11sharing_typeof_custom", "project")
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(project)); err != nil {
		t.Fatal(err)
	}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !(filepath.Base(path) == "sfdx-project.json" || strings.HasSuffix(path, ".cls-meta.xml")) {
			return err
		}
		c12WriteFile(t, path, []byte(strings.ReplaceAll(string(c12Read(t, path)), "68.0", api)))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return root
}
