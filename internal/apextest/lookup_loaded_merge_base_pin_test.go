package apextest

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// loadedPinBody holds the Apex helpers of the merge-base pins below. Each pin
// method fails with "R|" and the insert result, so the test compares the
// exact result, not only the absence of a denial.
const loadedPinBody = `static String r(Exception e) {
		if (e instanceof DmlException) { DmlException d = (DmlException) e; return d.getDmlType(0) + '@' + d.getDmlIndex(0) + ':' + String.join(d.getDmlFieldNames(0), ','); }
		return e.getTypeName();
	}
	static SObject ld(String t) { return Schema.getGlobalDescribe().get(t).newSObject(null, true); }
	static void pin(String result) { System.assert(false, 'R|' + result); }
	static String ins(List<SObject> rows) { try { insert rows; return 'ok'; } catch (Exception e) { return r(e); } }
	static String one(SObject row) { try { insert row; return 'ok'; } catch (Exception e) { return r(e); } }
	static String asUserList(List<SObject> rows) { try { insert as user rows; return 'ok'; } catch (Exception e) { return r(e); } }
	static String asUserOne(SObject row) { try { insert as user row; return 'ok'; } catch (Exception e) { return r(e); } }
	static String dbUserList(List<SObject> rows) { try { Database.insert(rows, AccessLevel.USER_MODE); return 'ok'; } catch (Exception e) { return r(e); } }
	static String dbUserOne(SObject row) { try { Database.insert(row, AccessLevel.USER_MODE); return 'ok'; } catch (Exception e) { return r(e); } }
	static String partial(SObject row) {
		Database.SaveResult s = Database.insert(row, false);
		return s.isSuccess() ? 'ok' : String.valueOf(s.getErrors()[0].getStatusCode());
	}
	static SObject evc() { SObject e = ld('Event'); e.put('DurationInMinutes', 30); e.put('ActivityDateTime', System.now()); return e; }
	static List<SObject> members(Integer n, String memberField, Boolean statusFirst) {
		Campaign c = new Campaign(Name = 'pin');
		insert c;
		Id member;
		if (memberField == 'ContactId') { Contact k = new Contact(LastName = 'pin'); insert k; member = k.Id; }
		else { Lead l = new Lead(LastName = 'pin', Company = 'pin'); insert l; member = l.Id; }
		List<SObject> out = new List<SObject>();
		for (Integer i = 0; i < n; i++) {
			SObject o = ld('CampaignMember');
			if (statusFirst && i == 0) { o.put('Status', 'Sent'); } else { o.put('CampaignId', c.Id); o.put(memberField, member); }
			out.add(o);
		}
		return out;
	}
	// cm builds loaded CampaignMember rows with CampaignId; per row, M puts a
	// Lead member, N puts LeadId null and O leaves the member unset.
	static List<SObject> cm(String pattern) {
		Campaign c = new Campaign(Name = 'pin');
		insert c;
		Lead l = new Lead(LastName = 'pin', Company = 'pin');
		insert l;
		List<SObject> out = new List<SObject>();
		for (String p : pattern.split('')) {
			SObject o = ld('CampaignMember');
			o.put('CampaignId', c.Id);
			if (p == 'M') o.put('LeadId', l.Id);
			if (p == 'N') o.put('LeadId', null);
			out.add(o);
		}
		return out;
	}
	static String dbIns(List<SObject> rows) { try { Database.insert(rows); return 'ok'; } catch (Exception e) { return r(e); } }
	static String dbOne(SObject row) { try { Database.insert(row); return 'ok'; } catch (Exception e) { return r(e); } }
	static List<SObject> rows(String t, Integer n, String field, Object value) {
		List<SObject> out = new List<SObject>();
		for (Integer i = 0; i < n; i++) { SObject o = ld(t); if (field != null) o.put(field, value); out.add(o); }
		return out;
	}`

type loadedPin struct {
	api, code, want string
	helpers         map[string]string
}

func loadedPinResults(t *testing.T, api string, methods map[string]string, helpers map[string]string) map[string]string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	var body strings.Builder
	body.WriteString("@IsTest private class LkpPinTest {\n" + loadedPinBody + "\n")
	names := make([]string, 0, len(methods))
	for name := range methods {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		body.WriteString("@IsTest static void " + name + "() { " + methods[name] + " }\n")
	}
	// The "@TestSetup" helper is a member of the pin class, not a file.
	if setup := helpers["@TestSetup"]; setup != "" {
		body.WriteString("@TestSetup static void pinSetup() { " + setup + " }\n")
	}
	body.WriteString("}\n")
	files := map[string]string{"classes/LkpPinTest.cls": body.String()}
	for name, source := range helpers {
		if name != "@TestSetup" {
			files[name] = source
		}
	}
	for name, source := range files {
		path := filepath.Join(root, "force-app/main/default", name)
		writeFile(t, path, source)
		kind := "ApexClass"
		if strings.HasPrefix(name, "triggers/") {
			kind = "ApexTrigger"
		}
		writeFile(t, path+"-meta.xml", "<"+kind+"><apiVersion>"+api+"</apiVersion><status>Active</status></"+kind+">")
	}
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"LkpPinTest"}, NoDiskCache: true, Parallelism: 1})
	out := map[string]string{}
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			result := string(c.Status)
			if c.Status == testreport.StatusPass {
				result = "Pass"
			} else if c.Problem != nil {
				result = c.Problem.NativeResultMessage()
				if i := strings.Index(result, "R|"); i >= 0 {
					result = result[i+2:]
				}
			}
			out[c.MethodName] = result
		}
	}
	return out
}

func checkLoadedPins(t *testing.T, pins map[string]loadedPin) {
	t.Helper()
	byAPI := map[string]map[string]string{}
	helpers := map[string]map[string]string{}
	for name, pin := range pins {
		if byAPI[pin.api] == nil {
			byAPI[pin.api], helpers[pin.api] = map[string]string{}, map[string]string{}
		}
		byAPI[pin.api][name] = pin.code
		for file, source := range pin.helpers {
			helpers[pin.api][file] = source
		}
	}
	for api, methods := range byAPI {
		t.Run(api, func(t *testing.T) {
			got := loadedPinResults(t, api, methods, helpers[api])
			for name := range methods {
				if got[name] != pins[name].want {
					t.Errorf("%s at %s:\n got  %q\n want %q (merge base)", name, api, got[name], pins[name].want)
				}
				if os.Getenv("GLADE_PIN_LOG") != "" {
					t.Logf("PIN %s %s %s", api, name, got[name])
				}
			}
		})
	}
}

// MERGE-BASE PIN: explicit USER_MODE inserts of loaded rows on shapes no row
// captures (userModeLoadedInsertRows): below the captured APIs, a scalar row,
// Database.insert with AccessLevel.USER_MODE for the statement-only objects,
// and every USER_MODE insert of an object without a USER_MODE row. Each
// keeps the exact merge-base result (observed at 1e29f7c0ae), which never
// loaded the fields.
func TestLookupUserModeLoadedKeepsMergeBase(t *testing.T) {
	checkLoadedPins(t, map[string]loadedPin{
		"recommendationAsUser55": {"55.0", `pin(asUserList(new List<SObject>{ld('Recommendation')}));`, "System.SecurityException", nil},
		"maintenanceAsUser67":    {"67.0", `pin(asUserList(new List<SObject>{ld('MaintenancePlan')}));`, "REQUIRED_FIELD_MISSING@0:StartDate,NextSuggestedMaintenanceDate,GenerationTimeframe", nil},
		"capacityAsUser60":       {"60.0", `pin(asUserList(new List<SObject>{ld('WorkforceCapacity')}));`, "ok", nil},
		"capacityUnitDbUser66":   {"66.0", `pin(dbUserList(new List<SObject>{ld('WorkforceCapacityUnit')}));`, "ok", nil},
		// Salesforce refuses an unfilled loaded Workload, so the merge base's "ok"
		// is not kept. In system mode it names the missing inputs at 50.0 (and
		// WorkloadSource at 68.0, which Glade does not). No row has user mode.
		// NATIVE null_order_setup/org.tsv:7,1749 L2Matrix workload istest
		"workloadAsUser68":       {"68.0", `pin(asUserOne(ld('Workload')));`, "REQUIRED_FIELD_MISSING@0:Name,StartDateTime,EndDateTime", nil},
		"campaignMemberAsUser67": {"67.0", `pin(asUserList(rows('CampaignMember', 2, null, null)));`, "REQUIRED_FIELD_MISSING@0:CampaignId", nil},
		"eventAsUser68":          {"68.0", `pin(asUserList(rows('Event', 2, 'Subject', 'x')));`, "ok", nil},
		// Entry-keyed objects: the u1 rows start at 58.0 and use `insert as
		// user` on a List<SObject>.
		"workspaceAsUser57":  {"57.0", `pin(asUserList(new List<SObject>{ld('ContentWorkspace')}));`, "System.SecurityException", nil},
		"permissionAsUser50": {"50.0", `pin(asUserList(new List<SObject>{ld('ContentWorkspacePermission')}));`, "REQUIRED_FIELD_MISSING@0:Name", nil},
		"workspaceScalar62":  {"62.0", `pin(asUserOne(ld('ContentWorkspace')));`, "REQUIRED_FIELD_MISSING@0:Name", nil},
		"swarmDbUserOne67":   {"67.0", `pin(dbUserOne(ld('Swarm')));`, "REQUIRED_FIELD_MISSING@0:Name,RelatedRecordId", nil},
		// DevopsEnvDeployment u1 rows (65.0-68.0) insert a List<SObject>.
		"devopsAsUserOne66": {"66.0", `pin(asUserOne(ld('DevopsEnvDeployment')));`, "REQUIRED_FIELD_MISSING@0:TargetDeployOrgId", nil},
		// ProductTransfer rows insert lists only.
		"transferScalar62": {"62.0", `pin(asUserOne(ld('ProductTransfer')));`, "REQUIRED_FIELD_MISSING@0:QuantitySent", nil},
		"transferDbOne66":  {"66.0", `pin(dbUserOne(ld('ProductTransfer')));`, "REQUIRED_FIELD_MISSING@0:QuantitySent", nil},
		// L6 review: u1 inserts one row and PtrBodies two; other row counts
		// keep merge base.
		"workspaceAsUserTwo62":   {"62.0", `pin(asUserList(rows('ContentWorkspace', 2, null, null)));`, "REQUIRED_FIELD_MISSING@0:Name", nil},
		"swarmAsUserTwo67":       {"67.0", `pin(asUserList(rows('Swarm', 2, null, null)));`, "REQUIRED_FIELD_MISSING@0:Name,RelatedRecordId", nil},
		"transferAsUserList62":   {"62.0", `pin(asUserList(rows('ProductTransfer', 1, null, null)));`, "REQUIRED_FIELD_MISSING@0:QuantitySent", nil},
		"transferDbList66":       {"66.0", `pin(dbUserList(rows('ProductTransfer', 3, null, null)));`, "REQUIRED_FIELD_MISSING@0:QuantitySent", nil},
		"productItemAsUserTwo62": {"62.0", `pin(asUserList(rows('ProductItem', 2, null, null)));`, "REQUIRED_FIELD_MISSING@0:LocationId,Product2Id,QuantityOnHand", nil},
	})
}

// MERGE-BASE PIN: the ProductTransfer dynamic-put rows (PtrExplicitLow,
// lookup_product_transfer_loaded/org.tsv:10-12) start at 60.0; no row puts a
// loaded default at 59.0 or below (loadedDefaultPutReadOnly), so the put keeps
// the merge-base acceptance there.
func TestLookupTransferPutBelowRowsKeepsMergeBase(t *testing.T) {
	pins := map[string]loadedPin{}
	for _, api := range []string{"55.0", "59.0"} {
		suffix := strings.ReplaceAll(api, ".0", "")
		for _, field := range []string{"ShipmentStatus", "IsProduct2Serialized"} {
			pins["put"+field+suffix] = loadedPin{api, `SObject o = ld('ProductTransfer'); try { o.put('` + field + `', null); pin('put'); } catch (Exception e) { pin(r(e)); }`, "put", nil}
		}
	}
	checkLoadedPins(t, pins)
}

const lkmShapeHelper = `public class LkmShapeHelper {
	public static String save(SObject row) {
		try { insert row; return 'ok'; } catch (DmlException e) { return e.getDmlType(0) + '@' + e.getDmlIndex(0) + ':' + String.join(e.getDmlFieldNames(0), ','); }
	}
}`

const lkmShapeShared = `public with sharing class LkmShapeShared {
	public static String save(SObject row) {
		try { insert row; return 'ok'; } catch (DmlException e) { return e.getDmlType(0) + '@' + e.getDmlIndex(0) + ':' + String.join(e.getDmlFieldNames(0), ','); }
	}
}`

// MERGE-BASE PIN: no row captures these shapes of a loaded CampaignMember or
// Event at 67.0-68.0 (the L4 review's LkmRelay, LkmSharing, LkmOrigin,
// LkmRows, LkmNull and LkmClone probes, and the L5 review's list rows that
// write a value but leave a required input unset). Each keeps the exact
// merge-base result (observed at 1e29f7c0ae). The captured shapes are the
// untouched scalar (lookup_model_loaded) and lists of two or three rows
// complete for insert (lookup_grid_loaded_lists).
func TestLookupScalarLoadedShapesKeepMergeBase(t *testing.T) {
	const memberRequired = "REQUIRED_FIELD_MISSING@0:CampaignId"
	pins := map[string]loadedPin{}
	for _, api := range []string{"67.0", "68.0"} {
		add := func(name, code, want string, helpers map[string]string) {
			pins[name+strings.ReplaceAll(api, ".0", "")] = loadedPin{api, code, want, helpers}
		}
		add("singletonList", `pin(ins(new List<SObject>{ld('CampaignMember')}));`, memberRequired, nil)
		add("singletonEvent", `pin(ins(new List<SObject>{ld('Event')}));`, "ok", nil)
		add("twoRows", `pin(ins(rows('CampaignMember', 2, null, null)));`, memberRequired, nil)
		add("mixedRows", `pin(ins(new List<SObject>{new CampaignMember(), ld('CampaignMember')}));`, memberRequired, nil)
		add("partial", `pin(partial(ld('CampaignMember')));`, "REQUIRED_FIELD_MISSING", nil)
		add("userMode", `pin(asUserOne(ld('Event')));`, "ok", nil)
		add("typedNull", `CampaignMember row = (CampaignMember) ld('CampaignMember'); row.LeadId = null; pin(one(row));`, memberRequired, nil)
		add("dynamicNull", `SObject row = ld('CampaignMember'); row.put('ContactId', null); pin(one(row));`, memberRequired, nil)
		add("shallowClone", `pin(one(ld('CampaignMember').clone(false, false)));`, memberRequired, nil)
		add("deepClone", `pin(one(ld('Event').clone(false, true)));`, "ok", nil)
		add("helper", `pin(LkmShapeHelper.save(ld('CampaignMember')));`, memberRequired, map[string]string{"classes/LkmShapeHelper.cls": lkmShapeHelper})
		add("withSharing", `pin(LkmShapeShared.save(ld('CampaignMember')));`, memberRequired, map[string]string{"classes/LkmShapeShared.cls": lkmShapeShared})
		add("runAsSelf", `System.runAs(new User(Id = UserInfo.getUserId())) { pin(one(ld('CampaignMember'))); }`, memberRequired, nil)
		// L5 review: a list row that writes a value but leaves a required
		// input (the campaign and member, or DurationInMinutes) unset.
		add("statusOnly", `pin(ins(rows('CampaignMember', 1, 'Status', 'Sent')));`, memberRequired, nil)
		add("statusOnlyTwo", `pin(ins(rows('CampaignMember', 2, 'Status', 'Sent')));`, memberRequired, nil)
		add("subjectOnlyTwo", `pin(ins(rows('Event', 2, 'Subject', 'x')));`, "ok", nil)
		// A singleton list complete for insert: the grid lists hold two or
		// three rows.
		add("completeSingleton", `SObject e = ld('Event'); e.put('DurationInMinutes', 30); e.put('ActivityDateTime', System.now()); pin(ins(new List<SObject>{e}));`, "ok", nil)
		// L6 review: the grid lists hold only loaded rows that are all
		// complete; a list with one incomplete or fresh row, four rows, or a
		// Contact member keeps merge base.
		add("completeThenStatus", `pin(ins(members(2, 'LeadId', true)));`, memberRequired, nil)
		add("completeThenSubject", `SObject s = ld('Event'); s.put('Subject', 'x'); pin(ins(new List<SObject>{s, evc()}));`, "ok", nil)
		add("freshThenComplete", `pin(ins(new List<SObject>{new Event(DurationInMinutes = 30, ActivityDateTime = System.now()), evc()}));`, "ok", nil)
		add("fourComplete", `pin(ins(new List<SObject>{evc(), evc(), evc(), evc()}));`, "ok", nil)
		add("contactMembers", `pin(ins(members(2, 'ContactId', false)));`, "ok", nil)
		// L7 review: CampaignMember lists were captured only as three rows
		// with a null-lookup row 0 (gridMembers, the captured shape), and
		// every capture inserts with the DML statement.
		add("leadMembersTwo", `pin(ins(cm('MM')));`, "ok", nil)
		add("leadMembersThree", `pin(ins(cm('MMM')));`, "ok", nil)
		add("nullRowLast", `pin(ins(cm('MMN')));`, "ok", nil)
		add("omittedRowFirst", `pin(ins(cm('OMM')));`, "ok", nil)
		add("databaseInsertList", `pin(dbIns(new List<SObject>{evc(), evc(), evc()}));`, "ok", nil)
		add("databaseInsertGrid", `pin(dbIns(cm('NMM')));`, "ok", nil)
		add("databaseInsertOne", `pin(dbOne(ld('CampaignMember')));`, memberRequired, nil)
		// L8 review: Event lists were captured only as the grid's three
		// child rows (row 0 puts the probed WhatId or WhoId null) and its two
		// parent rows (no WhatId or WhoId); a CampaignMember row 0 never
		// carried a ContactId.
		add("eventThreeNoLookup", `pin(ins(new List<SObject>{evc(), evc(), evc()}));`, "ok", nil)
		add("eventThreeAllLookups", `Account a = new Account(Name = 'pin'); insert a; List<SObject> l = new List<SObject>{evc(), evc(), evc()}; for (SObject e : l) e.put('WhatId', a.Id); pin(ins(l));`, "ok", nil)
		add("eventTwoWithLookup", `Account a = new Account(Name = 'pin'); insert a; List<SObject> l = new List<SObject>{evc(), evc()}; l[1].put('WhatId', a.Id); pin(ins(l));`, "ok", nil)
		add("eventNullRowLast", `Account a = new Account(Name = 'pin'); insert a; List<SObject> l = new List<SObject>{evc(), evc(), evc()}; l[0].put('WhatId', a.Id); l[1].put('WhatId', a.Id); l[2].put('WhatId', null); pin(ins(l));`, "ok", nil)
		add("memberRowZeroContact", `List<SObject> l = cm('NMM'); Contact k = new Contact(LastName = 'pin'); insert k; l[0].put('ContactId', k.Id); pin(ins(l));`, "ok", nil)
	}
	checkLoadedPins(t, pins)
}

// MERGE-BASE PIN: no CampaignMember or Event row inserts from @TestSetup
// (the L8 review's input). The setup records its insert result on an
// Account, which the test reads back.
func TestLookupLoadedSetupOriginKeepsMergeBase(t *testing.T) {
	const setup = `String result; try { insert Schema.getGlobalDescribe().get('CampaignMember').newSObject(null, true); result = 'ok'; } catch (Exception e) { result = r(e); } insert new Account(Name = result);`
	pins := map[string]loadedPin{}
	for _, api := range []string{"67.0", "68.0"} {
		pins["setupMember"+strings.ReplaceAll(api, ".0", "")] = loadedPin{api, `pin([SELECT Name FROM Account LIMIT 1].Name);`, "REQUIRED_FIELD_MISSING@0:CampaignId", map[string]string{"@TestSetup": setup}}
	}
	checkLoadedPins(t, pins)
}

// MERGE-BASE PIN: no CampaignMember or Event row runs with a project trigger
// on the object (the L8 review's P2).
func TestLookupLoadedTriggerKeepsMergeBase(t *testing.T) {
	trigger := map[string]string{"triggers/LkpPinEvent.trigger": "trigger LkpPinEvent on Event (before insert) { }"}
	pins := map[string]loadedPin{}
	for _, api := range []string{"67.0", "68.0"} {
		pins["triggerEvent"+strings.ReplaceAll(api, ".0", "")] = loadedPin{api, `pin(one(ld('Event')));`, "ok", trigger}
	}
	checkLoadedPins(t, pins)
}

// NATIVE lookup_user_mode_loaded/org.tsv, APIs 50.0-68.0: a loaded
// Recommendation or LiveChatTranscript inserted with AccessLevel.USER_MODE
// fails for its inaccessible loaded field before the checks on related records.
// Glade reports the related record first; the native column says what is owed.
func TestLookupUserModeLoadedKnownDifferences(t *testing.T) {
	checkLoadedPins(t, map[string]loadedPin{
		// native CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY@0:IsActionActive
		"recommendationDbUser62": {"62.0", `pin(dbUserOne(ld('Recommendation')));`, "REQUIRED_FIELD_MISSING@0:ActionReference", nil},
		// native CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY@0:IsChatbotSession
		"transcriptDbUser66": {"66.0", `pin(dbUserList(new List<SObject>{ld('LiveChatTranscript')}));`, "INSUFFICIENT_ACCESS_OR_READONLY@0:Id", nil},
	})
}
