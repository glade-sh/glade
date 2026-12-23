package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInactivePrincipalInTestNativeConformance(t *testing.T) {
	const principals = "testdata/conformance/g2p_ura_principals"
	const deletes = "testdata/conformance/g2p_ura_test_delete"
	const templateClass = "G2UserDelete50"
	source, err := os.ReadFile(filepath.Join(deletes, templateClass+".cls"))
	if err != nil {
		t.Fatal(err)
	}
	rows := readNativeTSV(t, filepath.Join(deletes, "org.tsv"))
	if len(rows) != 19 {
		t.Fatalf("captured %d delete rows, want 19", len(rows))
	}
	seen := 0
	for index, row := range readNativeTSV(t, filepath.Join(principals, "org.tsv")) {
		if row["route"] != "istest" {
			continue
		}
		api := fmt.Sprintf("%d.0", 50+seen)
		if seen >= len(rows) || row["api"] != api {
			t.Fatalf("unexpected principal row at %s/org.tsv:%d", principals, index+2)
		}
		deleteRow := rows[seen]
		if deleteRow["api"] != api || deleteRow["route"] != "istest" || deleteRow["case"] != "atomicDelete" {
			t.Fatalf("unexpected delete row at %s/org.tsv:%d", deletes, seen+2)
		}
		t.Run(api, func(t *testing.T) {
			const flagsClass = "G2UraTests50"
			root := newDeclaredPrivateCaseProject(t, principals, api)
			writeDeclaredPrivateCaseClass(t, root, principals, api, flagsClass, "inactive.istest.cls")
			t.Logf("NATIVE inactive-principal internal/apextest/%s/org.tsv:%d istest %s", principals, index+2, api)
			assertPrincipalTestObservation(t, root, flagsClass, row["case"], "G2URA ", row["observation"])

			root = t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			class := fmt.Sprintf("G2UserDelete%d", 50+seen)
			path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
			writeFile(t, path, strings.Replace(string(source), templateClass, class, 1))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			t.Logf("NATIVE inactive User atomic delete internal/apextest/%s/org.tsv:%d istest %s", deletes, seen+2, api)
			assertPrincipalTestObservation(t, root, class, deleteRow["case"], "G2DELETE ", deleteRow["observation"])
		})
		seen++
	}
	if seen != len(rows) {
		t.Fatalf("tested %d Apex API versions, want %d", seen, len(rows))
	}
}

func assertPrincipalTestObservation(t *testing.T, root, class, method, marker, want string) {
	t.Helper()
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, SelectedMethod: method, Parallelism: 1, NoDiskCache: true})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
		t.Fatalf("missing native observation: %+v", run.Summary())
	}
	message := run.Suites[0].Cases[0].Problem.Message
	if got, ok := strings.CutPrefix(message, "Assertion Failed: "+marker); !ok || got != want {
		t.Errorf("Glade %q, native %q", message, want)
	}
}

// NATIVE unsaved delete_without_id/org.tsv User/dbp anonymous 67.0
func TestPartialUserDeletePreflight(t *testing.T) {
	for _, tc := range []struct{ name, api, body string }{
		{"unsaved", "67.0", `
   try {
    Database.delete(new List<SObject>{new User()}, false);
    System.assert(false, 'Expected a missing Id error');
   } catch (ListException e) { System.assertEquals('Invalid id at index 0: null', e.getMessage()); }`},
		{"runAs", "67.0", `
   User u = new User(Alias='deluser', LastName='Delete fixture', Email='delete@example.invalid',
    EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US', LocaleSidKey='en_US', TimeZoneSidKey='America/Los_Angeles',
    Username='del.'+DateTime.now().getTime()+'@example.invalid', ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id);
   insert u;
   System.runAs(u) {
    Integer beforeDelete = Limits.getDmlStatements();
    Database.DeleteResult r = Database.delete(new List<SObject>{u}, false)[0];
    System.assertEquals('DELETE_FAILED', String.valueOf(r.getErrors()[0].getStatusCode()));
    System.assertEquals(u.Id, r.getId());
    System.assertEquals(0, Limits.getDmlStatements() - beforeDelete);
   }`},
		{"maintenance", "62.0", `
   User u = new User(Id=UserInfo.getUserId()); Test.setReadOnlyApplicationMode(true);
   Database.DeleteResult r = Database.delete(new List<SObject>{u}, false)[0];
   System.assertEquals('INSERT_UPDATE_DELETE_NOT_ALLOWED_DURING_MAINTENANCE', String.valueOf(r.getErrors()[0].getStatusCode()));
   System.assertEquals(u.Id, r.getId());`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newSalesforceSurfaceProject(t, `{"sourceApiVersion":"`+tc.api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			p.writeClass("UserDeleteChecks", "@IsTest private class UserDeleteChecks { @IsTest static void checkDelete() {"+tc.body+"} }")
			writeFile(t, filepath.Join(p.root, "force-app/main/classes/UserDeleteChecks.cls-meta.xml"), "<ApexClass><apiVersion>"+tc.api+"</apiVersion></ApexClass>")
			p.assertSinglePassingRun()
		})
	}
}
