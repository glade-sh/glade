package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

func capturedLines(t *testing.T, api, body string) []string {
	t.Helper()
	root := t.TempDir()
	class := filepath.Join(root, "force-app", "main", "default", "classes", "Probe.cls")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	writeFile(t, class, "@IsTest private class Probe {\n"+body+"\n}")
	writeFile(t, class+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
	report := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
	for _, suite := range report.Suites {
		for _, c := range suite.Cases {
			if c.Problem != nil {
				if _, lines, ok := strings.Cut(c.Problem.Message, "CAPTURE\n"); ok {
					return strings.Split(lines, "\n")
				}
			}
			t.Fatalf("no answers: %+v", c.Problem)
		}
	}
	t.Fatal("no test ran")
	return nil
}

// From 67.0 the removed clause is refused before the GROUP BY is read, for a
// date function that the user may read as for one that is denied.
// NATIVE user_mode_access_modes/org.tsv Ag7SeAgg date_q, soql_access_mode_order/org.tsv dGroup
func TestRemovedSecurityEnforcedRefusesGroupedDateFunctions(t *testing.T) {
	for api, want := range map[string]string{"66.0": "ok", "67.0": "refused", "68.0": "refused"} {
		lines := capturedLines(t, api, ` @IsTest static void run(){
  List<String> o=new List<String>();
  for(String f:new List<String>{'CALENDAR_YEAR','CALENDAR_MONTH','DAY_ONLY'}) {
   try{ Database.query('SELECT '+f+'(CreatedDate) y FROM Account WITH SECURITY_ENFORCED GROUP BY '+f+'(CreatedDate)'); o.add('ok'); }
   catch(QueryException e){ o.add(e.getMessage()=='WITH SECURITY_ENFORCED is no longer supported, use WITH USER_MODE instead.'?'refused':e.getMessage()); }
  }
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }`)
		if got := strings.Join(lines, " "); got != strings.Join([]string{want, want, want}, " ") {
			t.Errorf("API %s: %s", api, got)
		}
	}
}

// No captured row shows WhatId on an Account's Tasks or Events that do not
// select it, so the JSON of these rows stays as in Glade 0.4.3.
func TestAccountActivityRowsKeepUnselectedLookupOut(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "67.0"} {
		lines := capturedLines(t, api, ` static String j(SObject a, String rel){ return String.valueOf(JSON.serialize(a.getSObjects(rel)[0]).contains('"WhatId"')); }
 @IsTest static void run(){
  Account a=new Account(Name='A'); insert a; Id aid=a.Id;
  insert new Task(Subject='S',WhatId=aid);
  insert new Event(Subject='S',WhatId=aid,DurationInMinutes=1,ActivityDateTime=System.now());
  List<String> o=new List<String>();
  for(String r:new List<String>{'Tasks','Events'}) {
   o.add(j(Database.query('SELECT Id,(SELECT Id FROM '+r+') FROM Account WHERE Id=:aid'),r));
   o.add(j(Database.query('SELECT Id,(SELECT Id FROM '+r+' LIMIT 1) FROM Account WHERE Id=:aid'),r));
   o.add(j(Database.query('SELECT Id,(SELECT Id,WhatId FROM '+r+') FROM Account WHERE Id=:aid'),r));
  }
  o.add(j([SELECT Id,(SELECT Id FROM Tasks) FROM Account WHERE Id=:aid],'Tasks'));
  System.assert(false,'CAPTURE\n'+String.join(o,'\n'));
 }`)
		static := "true"
		if api == "67.0" {
			static = "false"
		}
		if got, want := strings.Join(lines, " "), "false false true false false true "+static; got != want {
			t.Errorf("API %s: %s, want %s", api, got, want)
		}
	}
}
