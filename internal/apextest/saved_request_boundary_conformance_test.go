package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

// The submissions contain statements and no saved class. Salesforce stopped at
// the first token. The runnable methods below check the local merge-base
// contract separately from the native compile outcomes.
// NATIVE request_text_insert internal/apextest/testdata/conformance/saved_request_lookup/org.tsv:2 istest 65.0
// NATIVE request_text_insert internal/apextest/testdata/conformance/saved_request_lookup/org.tsv:3 istest 66.0
// NATIVE request_text_insert internal/apextest/testdata/conformance/saved_request_lookup/org.tsv:4 istest 67.0
// NATIVE request_text_insert internal/apextest/testdata/conformance/saved_request_lookup/org.tsv:5 istest 68.0
// NATIVE request_constructor_get internal/apextest/testdata/conformance/saved_request_lookup/org.tsv:6 istest 65.0
// NATIVE request_constructor_get internal/apextest/testdata/conformance/saved_request_lookup/org.tsv:7 istest 66.0
// NATIVE request_constructor_get internal/apextest/testdata/conformance/saved_request_lookup/org.tsv:8 istest 67.0
// NATIVE request_constructor_get internal/apextest/testdata/conformance/saved_request_lookup/org.tsv:9 istest 68.0
// NATIVE request_user_parent internal/apextest/testdata/conformance/saved_request_lookup/org.tsv:10 istest 65.0
// NATIVE request_user_parent internal/apextest/testdata/conformance/saved_request_lookup/org.tsv:11 istest 66.0
// NATIVE request_user_parent internal/apextest/testdata/conformance/saved_request_lookup/org.tsv:12 istest 67.0
// NATIVE request_user_parent internal/apextest/testdata/conformance/saved_request_lookup/org.tsv:13 istest 68.0
// NATIVE request_relay internal/apextest/testdata/conformance/saved_request_lookup/org.tsv:14 istest 68.0
// NATIVE request_standard_fields internal/apextest/testdata/conformance/saved_request_lookup/org.tsv:15 istest 65.0
// NATIVE request_standard_fields internal/apextest/testdata/conformance/saved_request_lookup/org.tsv:16 istest 66.0
// NATIVE request_standard_fields internal/apextest/testdata/conformance/saved_request_lookup/org.tsv:17 istest 67.0
// NATIVE request_standard_fields internal/apextest/testdata/conformance/saved_request_lookup/org.tsv:18 istest 68.0
// NATIVE request_filter internal/apextest/testdata/conformance/saved_request_lookup/org.tsv:19 istest 65.0
// NATIVE request_filter internal/apextest/testdata/conformance/saved_request_lookup/org.tsv:20 istest 66.0
// NATIVE request_filter internal/apextest/testdata/conformance/saved_request_lookup/org.tsv:21 istest 67.0
// NATIVE request_filter internal/apextest/testdata/conformance/saved_request_lookup/org.tsv:22 istest 68.0
func TestSavedRequestLookupSubmissions(t *testing.T) {
	const dir = "testdata/conformance/saved_request_lookup"
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	type probe struct{ body, token, baseline string }
	probes := map[string]probe{}
	for _, c := range tier2NativeRows(t, dir+"/cases.tsv") {
		if len(c) != 4 {
			t.Fatalf("invalid case %q", c)
		}
		body := read(c[0] + ".apex")
		submitted := body + fmt.Sprintf("System.assertEquals('%s', outcome);\n", c[2])
		if len(apexast.ParseSource(c[0]+".cls", submitted).Declarations) != 0 {
			t.Fatalf("%s unexpectedly declares a saved test class", c[0])
		}
		probes[c[0]] = probe{body, c[1], c[3]}
	}
	seen := map[string]bool{}
	for i, row := range tier2NativeRows(t, dir+"/org.tsv") {
		if len(row) != 9 {
			t.Fatalf("invalid org.tsv:%d", i+2)
		}
		id, api := row[0], row[1]
		p, ok := probes[id]
		key := id + "/" + api
		if !ok || seen[key] || row[2] != "istest" || row[3] != "false" || row[4] != "false" ||
			row[5] != id+": Unexpected token '"+p.token+"'." || row[6] != api || row[7] != "n/a" || row[8] != "n/a" {
			t.Fatalf("unexpected org.tsv:%d: %q", i+2, row)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			body := p.body + fmt.Sprintf("System.assertEquals('%s', outcome);", p.baseline)
			if id == "request_relay" {
				testRequestLookupRelay(t, api, "66.0", body, read("VersionBridge.cls"), read("RequestWriter.cls"))
				return
			}
			checkLookupBoundary(t, api, plainLookupOrg, "", body)
		})
	}
	if len(seen) != 21 || len(probes) != 6 {
		t.Fatalf("got %d cases and %d submissions", len(probes), len(seen))
	}
}

func testRequestLookupRelay(t *testing.T, api, bridgeAPI, body, bridge, writer string) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"app","default":true},{"path":"support"}]}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), plainLookupOrg)
	writeFile(t, filepath.Join(root, "config/other.json"), "{}")
	write := func(pkg, name, version, src string) {
		path := filepath.Join(root, pkg, "main/default/classes", name+".cls")
		writeFile(t, path, src)
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+version+"</apiVersion></ApexClass>")
	}
	write("support", "RequestWriter", "68.0", writer)
	write("support", "VersionBridge", bridgeAPI, bridge)
	write("app", "LookupEntry", api, "@IsTest private class LookupEntry { @IsTest static void probe() {"+body+"} }")
	result := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"LookupEntry"}, Parallelism: 1, NoDiskCache: true})
	if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
		t.Fatalf("relay: %+v", result.Suites)
	}
	if c := result.Suites[0].Cases[0]; c.Status != testreport.StatusPass || c.Problem != nil {
		t.Fatalf("relay: %s %+v", c.Status, c.Problem)
	}
}

const rejectRequestPut = `
  SObject child = DevopsRequestInfo.SObjectType.newSObject(null, true);
  try {
    child.put('ParentRequestInfoId', null);
    System.assert(false, 'unexpected assignment');
  } catch (SObjectException e) { System.assert(e.getMessage().contains('Invalid field')); }
`

func TestAnonymousRequestLookup(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"app","default":true}]}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), plainLookupOrg)
	index := loadTestIndex(t, root)
	org := projectConformanceOrg(t, index, "68.0")
	storage.EnsureStandardObject(&org, "DevopsRequestInfo")
	program, err := vm.CompileAnonymousWithOptions(rejectRequestPut, vm.CompileOptions{APIVersion: "68.0"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org}).execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestSavedRequestLookupScope(t *testing.T) {
	const body = `
  SObject root = DevopsRequestInfo.SObjectType.newSObject(null, true);
  insert new List<SObject>{root};
  String field = 'parentRequestInfoId';
  for (Object bad : new List<Object>{'other', UserInfo.getUserId(), String.valueOf(root.Id)}) {
    SObject child = DevopsRequestInfo.SObjectType.newSObject(null, true);
    try { child.put(field, bad); System.assert(false, 'bad input accepted: '+bad); }
    catch (SObjectException e) { System.assert(e.getMessage().contains('Invalid field')); }
  }
  SObject typed = new DevopsRequestInfo(ParentRequestInfoId = root.Id);
  System.assertEquals(root.Id, typed.get(field));
  try { insert new List<SObject>{typed}; System.assert(false, 'typed insert'); }
  catch (DmlException e) { System.assertEquals('INVALID_FIELD_FOR_INSERT_UPDATE', String.valueOf(e.getDmlType(0))); }
  for(String query : new List<String>{
    // The Id-only ordering capture is at 67.0. This control runs at 68.0.
    'SELECT Id FROM DevopsRequestInfo ORDER BY ParentRequestInfoId',
    'SELECT Id, ParentRequestInfoId FROM DevopsRequestInfo WHERE ParentRequestInfoId = null',
    'SELECT Id, ParentRequestInfoId FROM DevopsRequestInfo WITH SYSTEM_MODE'
  }) {
    try { Database.query(query); System.assert(false, query); }
    catch (QueryException e) {}
  }
  try {
    List<DevopsRequestInfo> typedRows = [SELECT Id, ParentRequestInfoId FROM DevopsRequestInfo];
    System.assert(false, 'inline query');
  } catch (QueryException e) {}
  try { Database.query('SELECT FIELDS(ALL) FROM DevopsRequestInfo LIMIT 1'); System.assert(false); }
  catch (QueryException e) { System.assert(e.getMessage().contains('unbounded')); }
`
	checkLookupBoundary(t, "68.0", plainLookupOrg, "", body)
	checkLookupBoundary(t, "68.0", plainLookupOrg, "", "new Guard().run();", "private with sharing class Guard { public void run() {"+rejectRequestPut+"} }")
}

// NATIVE lookup-order internal/apextest/testdata/conformance/nulls_order_standard_lookups/org.tsv:545 saved 67.0
// Keep other versions, direct filters, explicit modes and inline queries on
// the original field inventory even when the order key is the same.
func TestSavedRequestLookupOrderBoundary(t *testing.T) {
	const otherAPI = `
  try {
    Database.query('SELECT Id FROM DevopsRequestInfo WHERE Id IN :ids ORDER BY ParentRequestInfoId');
    System.assert(false, 'unexpected order key');
  } catch (QueryException e) {}
`
	const setup = `
  SObject parent = DevopsRequestInfo.SObjectType.newSObject(null, true);
  insert new List<SObject>{parent};
  Set<Id> ids = new Set<Id>{parent.Id};
`
	for _, api := range []string{"65.0", "66.0", "68.0"} {
		t.Run(api, func(t *testing.T) { checkLookupBoundary(t, api, plainLookupOrg, "", setup+otherAPI) })
	}
	checkLookupBoundary(t, "67.0", plainLookupOrg, "", setup+`
  for (String query : new List<String>{
    'SELECT Id FROM DevopsRequestInfo WHERE ParentRequestInfoId = null ORDER BY ParentRequestInfoId',
    'SELECT Id FROM DevopsRequestInfo WHERE ParentRequestInfo.Id = null ORDER BY ParentRequestInfoId',
    'SELECT Name FROM DevopsRequestInfo ORDER BY ParentRequestInfoId',
    'SELECT Id FROM DevopsRequestInfo ORDER BY ParentRequestInfoId LIMIT 1',
    'SELECT Id FROM DevopsRequestInfo WITH USER_MODE ORDER BY ParentRequestInfoId',
    'SELECT FIELDS(STANDARD) FROM DevopsRequestInfo ORDER BY ParentRequestInfoId LIMIT 1',
    'SELECT Id FROM DevopsRequestInfo ORDER BY ParentRequestInfoId ALL ROWS'
  }) {
    try { Database.query(query); System.assert(false, query); }
    catch (QueryException e) {}
  }
  try {
    List<DevopsRequestInfo> rows = [SELECT Id FROM DevopsRequestInfo WHERE Id IN :ids ORDER BY ParentRequestInfoId];
    System.assert(false, 'inline order key');
  } catch (QueryException e) {}
`)
}

// NATIVE request_partial_insert internal/apextest/testdata/conformance/saved_request_operations/org.tsv:21 istest 68.0
// NATIVE request_scalar_statement internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:5 istest 68.0
// NATIVE request_partial_linked internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:9 istest 68.0
// NATIVE request_default_scalar internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:13 istest 68.0
// NATIVE request_partial_list internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:17 istest 68.0
// NATIVE request_blank_partial internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:21 istest 68.0
// The captured insert routes save the dynamic input. Routes without a row
// keep the merge-base insert, which rejects the undeclared field (R7):
// clones, record DMLOptions, a DMLOptions argument, explicit access levels,
// insert as user or system, Database.insert(rows, true) and multi-row
// Database lists.
func TestSavedRequestLookupPartialBoundary(t *testing.T) {
	checkLookupBoundary(t, "68.0", plainLookupOrg, "", `
  SObject parent = DevopsRequestInfo.SObjectType.newSObject(null, true);
  insert new List<SObject>{parent};
  SObject child = DevopsRequestInfo.SObjectType.newSObject(null, true);
  child.put('ParentRequestInfoId', parent.Id);
  SObject held = child.clone();
  insert child;
  Id childId = child.Id;
  List<SObject> read = Database.query('SELECT Id, ParentRequestInfoId FROM DevopsRequestInfo WHERE Id = :childId');
  System.assertEquals(parent.Id, read[0].get('ParentRequestInfoId'));

  SObject configured = DevopsRequestInfo.SObjectType.newSObject(null, true);
  configured.put('ParentRequestInfoId', parent.Id);
  configured.setOptions(new Database.DMLOptions());
  SObject a = DevopsRequestInfo.SObjectType.newSObject(null, true);
  a.put('ParentRequestInfoId', parent.Id);
  SObject b = DevopsRequestInfo.SObjectType.newSObject(null, true);
  b.put('ParentRequestInfoId', null);
  SObject c = DevopsRequestInfo.SObjectType.newSObject(null, true);
  c.put('ParentRequestInfoId', parent.Id);
  SObject d = DevopsRequestInfo.SObjectType.newSObject(null, true);
  d.put('ParentRequestInfoId', parent.Id);
  SObject e = DevopsRequestInfo.SObjectType.newSObject(null, true);
  e.put('ParentRequestInfoId', parent.Id);
  List<Database.SaveResult> partial = new List<Database.SaveResult>{
    Database.insert(held, false),
    Database.insert(configured, false),
    Database.insert(a, false, AccessLevel.SYSTEM_MODE),
    Database.insert(c, false, AccessLevel.USER_MODE),
    Database.insert(d, new Database.DMLOptions())
  };
  partial.addAll(Database.insert(new List<SObject>{b, e}, false));
  for (Database.SaveResult sr : partial) {
    System.assert(!sr.isSuccess(), sr);
    System.assertEquals('INVALID_FIELD_FOR_INSERT_UPDATE', String.valueOf(sr.getErrors()[0].getStatusCode()), sr);
  }
  SObject strict = DevopsRequestInfo.SObjectType.newSObject(null, true);
  strict.put('ParentRequestInfoId', parent.Id);
  SObject asUser = DevopsRequestInfo.SObjectType.newSObject(null, true);
  asUser.put('ParentRequestInfoId', parent.Id);
  SObject asSystem = DevopsRequestInfo.SObjectType.newSObject(null, true);
  asSystem.put('ParentRequestInfoId', null);
  Integer rejected = 0;
  try { Database.insert(strict, true); } catch (DmlException ex) { rejected++; System.assertEquals('INVALID_FIELD_FOR_INSERT_UPDATE', String.valueOf(ex.getDmlType(0))); }
  try { insert as user asUser; } catch (DmlException ex) { rejected++; System.assertEquals('INVALID_FIELD_FOR_INSERT_UPDATE', String.valueOf(ex.getDmlType(0))); }
  try { insert as system asSystem; } catch (DmlException ex) { rejected++; System.assertEquals('INVALID_FIELD_FOR_INSERT_UPDATE', String.valueOf(ex.getDmlType(0))); }
  System.assertEquals(3, rejected);
`)
}

// NATIVE request_dynamic_get internal/apextest/testdata/conformance/saved_request_insert_shapes/org.tsv:25 istest 68.0
// Only the captured read returns the input: the exact field name on the
// original row before insert, after a parent Id. A null input, an Id then
// null, a clone and another spelling keep the merge-base rejection (R7).
// The row read back after a captured insert keeps the pre-round result
// (parent 121e3598 had the same guard).
func TestSavedRequestLookupGetBoundary(t *testing.T) {
	checkLookupBoundary(t, "68.0", plainLookupOrg, "", `
  SObject parent = DevopsRequestInfo.SObjectType.newSObject(null, true);
  insert new List<SObject>{parent};
  SObject child = DevopsRequestInfo.SObjectType.newSObject(null, true);
  child.put('ParentRequestInfoId', parent.Id);
  System.assertEquals(parent.Id, child.get('ParentRequestInfoId'));
  SObject blank = DevopsRequestInfo.SObjectType.newSObject(null, true);
  blank.put('ParentRequestInfoId', null);
  SObject reset = DevopsRequestInfo.SObjectType.newSObject(null, true);
  reset.put('ParentRequestInfoId', parent.Id);
  reset.put('ParentRequestInfoId', null);
  SObject inserted = DevopsRequestInfo.SObjectType.newSObject(null, true);
  inserted.put('ParentRequestInfoId', parent.Id);
  insert inserted;
  String outcome = '';
  for (SObject row : new List<SObject>{blank, reset, child.clone(), inserted}) {
    try { row.get('ParentRequestInfoId'); outcome += 'read:'; } catch (SObjectException ex) { outcome += 'rejected:'; }
  }
  try { child.get('parentrequestinfoid'); outcome += 'read'; } catch (SObjectException ex) { outcome += 'rejected'; }
  System.assertEquals('rejected:rejected:rejected:read:rejected', outcome);
`)
}

// NATIVE request-info-parent internal/apextest/testdata/conformance/historical_lookup_debug/request-info-parent/org.tsv:6 saved 68.0
// A same-API call must still support dynamic assignment through the extra
// package. One valid dynamic input must not authorize a typed sibling.
func TestSavedRequestLookupWriteOrigin(t *testing.T) {
	const body = `
  SObject parent = DevopsRequestInfo.SObjectType.newSObject(null, true);
  insert new List<SObject>{parent};
  SObject child = DevopsRequestInfo.SObjectType.newSObject(null, true);
  child.put('pArEnTrequestinfoid', parent.Id);
  SObject typed = new DevopsRequestInfo(ParentRequestInfoId = UserInfo.getUserId());
  try { insert new List<SObject>{child, typed}; System.assert(false); }
  catch (DmlException e) {
    System.assertEquals(1, e.getDmlIndex(0));
    System.assertEquals('INVALID_FIELD_FOR_INSERT_UPDATE', String.valueOf(e.getDmlType(0)));
  }
  insert new List<SObject>{child};
  Id childId = child.Id;
  List<SObject> read = Database.query('SELECT Id, parentrequestinfoid FROM DevopsRequestInfo WHERE Id = :childId');
  System.assertEquals(parent.Id, read[0].get('ParentRequestInfoId'));
`
	testRequestLookupRelay(t, "68.0", "68.0", "VersionBridge.forward();",
		"@isTest public without sharing class VersionBridge { public static void forward() { RequestWriter.check(); } }",
		"@isTest public without sharing class RequestWriter { public static void check() { /* same API */ "+body+"} }")
}
