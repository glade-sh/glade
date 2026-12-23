package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

// The native Work Capacity rows all insert three rows: an explicit-null
// ServiceTerritoryId first, then two rows that reference live
// ServiceTerritory parents. The capture of these other statement shapes did
// not compile, so it gives no runtime row
// (work_capacity_insert_boundary/org.tsv:2-28 istest 62.0,67.0,68.0). Each
// keeps the merge-base insert outcome.
func TestWorkCapacityInsertBoundary(t *testing.T) {
	attempts := map[string][]string{}
	for _, row := range readNativeTSV(t, filepath.Join("testdata/conformance/work_capacity_insert_boundary", "org.tsv")) {
		if row["route"] != "istest" || row["compiled"] != "false" {
			t.Fatalf("unexpected capture row %v", row)
		}
		attempts[row["id"]] = append(attempts[row["id"]], row["api"])
	}
	const complete = `SObject row=WorkCapacityUsage.SObjectType.newSObject(null,true);
row.put('StartDate',Date.today()); row.put('EndDate',Date.today());
row.put('LimitationValue',1); row.put('TimeConsumedInMinutes',1);
`
	const territory = `OperatingHours hours=new OperatingHours(Name='Day shift',TimeZone='America/Los_Angeles'); insert hours;
ServiceTerritory area=new ServiceTerritory(Name='North',OperatingHoursId=hours.Id); insert area;
`
	outcome := func(statement, describe string) string {
		return "String outcome='success';\ntry { " + statement + " } catch (DmlException e) { outcome=" + describe + "; }\n"
	}
	// usage fills the required WorkCapacityUsage inputs through describe and
	// assigns ServiceTerritoryId only when asked.
	const usage = `static SObject usage(Boolean assign, Id territory) {
 Schema.SObjectType t=Schema.getGlobalDescribe().get('workcapacityusage');
 SObject row=t.newSObject(null,true);
 for (Schema.SObjectField f : t.getDescribe().fields.getMap().values()) {
  Schema.DescribeFieldResult d=f.getDescribe(); String name=d.getName();
  if (!d.isCreateable() || d.isNillable() || d.isDefaultedOnCreate() || name=='ServiceTerritoryId' || row.get(name)!=null) continue;
  Schema.DisplayType ty=d.getType();
  if (ty==Schema.DisplayType.DATE) row.put(name,Date.today());
  else if (ty==Schema.DisplayType.DATETIME) row.put(name,System.now());
  else if (ty==Schema.DisplayType.INTEGER || ty==Schema.DisplayType.DOUBLE || ty==Schema.DisplayType.CURRENCY || ty==Schema.DisplayType.PERCENT) row.put(name,1);
  else if (ty==Schema.DisplayType.STRING || ty==Schema.DisplayType.TEXTAREA) row.put(name,'Synthetic');
  else if (ty==Schema.DisplayType.BOOLEAN) row.put(name,false);
  else if (ty==Schema.DisplayType.PICKLIST) { for (Schema.PicklistEntry p : d.getPicklistValues()) { if (p.isActive()) { row.put(name,p.getValue()); break; } } }
 }
 if (assign) row.put('ServiceTerritoryId',territory);
 return row;
}
static List<Id> territories(Integer n) {
 OperatingHours hours=new OperatingHours(Name='Synthetic hours',TimeZone='America/Los_Angeles'); insert hours;
 List<ServiceTerritory> areas=new List<ServiceTerritory>();
 for (Integer i=0;i<n;i++) areas.add(new ServiceTerritory(Name='Synthetic area '+i,OperatingHoursId=hours.Id));
 insert areas;
 List<Id> ids=new List<Id>(); for (ServiceTerritory a : areas) ids.add(a.Id);
 return ids;
}`
	composed := func(rows string) string {
		return "List<Id> ids=territories(2);\nList<SObject> rows=new List<SObject>{" + rows + "};\n" +
			outcome("insert as system rows;", "String.valueOf(e.getDmlType(0))+'@'+e.getDmlIndex(0)") +
			"System.assertEquals('success',outcome);"
	}
	type boundary struct {
		body    string
		helpers []string
	}
	cases := map[string]boundary{
		"blank_null": {body: `SObject row=WorkCapacityUsage.SObjectType.newSObject(); row.put('ServiceTerritoryId',null);
List<SObject> rows=new List<SObject>{row};
` + outcome("insert rows;", "String.valueOf(e.getDmlType(0))") + `System.assertEquals('REQUIRED_FIELD_MISSING',outcome);`},
		"deleted_territory": {body: territory + `Id previous=area.Id; delete area;
` + complete + `row.put('ServiceTerritoryId',previous); List<SObject> rows=new List<SObject>{row};
` + outcome("insert rows;", "String.valueOf(e.getDmlType(0))") + `System.assertEquals('ENTITY_IS_DELETED',outcome);`},
		"long_input": {body: complete + `row.put('ServiceTerritoryId',null); row.put('SvcApptFieldValue','X'.repeat(300));
List<SObject> rows=new List<SObject>{row};
` + outcome("insert rows;", "String.valueOf(e.getDmlType(0))") + `System.assertEquals('STRING_TOO_LONG',outcome);`},
		"omitted_first": {body: complete + `row.put('ServiceTerritoryId',null); List<SObject> rows=new List<SObject>{row};
SObject first=WorkCapacityUsage.SObjectType.newSObject(null,true);
first.put('StartDate',Date.today()); first.put('EndDate',Date.today());
first.put('LimitationValue',1); first.put('TimeConsumedInMinutes',1); rows.add(0,first);
` + outcome("insert rows;", "e.getMessage()") + `System.assertEquals('success',outcome);`},
		"one_territory": {body: territory + complete + `row.put('ServiceTerritoryId',area.Id); List<SObject> rows=new List<SObject>{row};
` + outcome("insert rows;", "e.getMessage()") + `System.assertEquals('success',outcome);`},
		"two_errors": {body: complete + `row.put('ServiceTerritoryId',null); List<SObject> rows=new List<SObject>{row};
SObject other=WorkCapacityUsage.SObjectType.newSObject(null,true);
other.put('StartDate',Date.today()); other.put('EndDate',Date.today());
other.put('LimitationValue',1); other.put('TimeConsumedInMinutes',1);
other.put('ServiceTerritoryId',null); rows.add(other);
` + outcome("insert as system rows;", "e.getMessage()") + `System.assertEquals('success',outcome);`},
		// Two rows: explicit null, then live.
		"capacity_pair": {body: composed("usage(true,null), usage(true,ids[0])"), helpers: []string{usage}},
		// Live, live, then explicit null.
		"capacity_null_last": {body: composed("usage(true,ids[0]), usage(true,ids[1]), usage(true,null)"), helpers: []string{usage}},
		// Omitted, explicit null, live.
		"capacity_omitted_mix": {body: composed("usage(false,null), usage(true,null), usage(true,ids[0])"), helpers: []string{usage}},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			if got := strings.Join(attempts[name], ","); got != "62.0,67.0,68.0" {
				t.Fatalf("capture attempts for %s: %q", name, got)
			}
			for _, api := range []string{"62.0", "67.0", "68.0"} {
				checkLookupBoundary(t, api, plainLookupOrg, "", test.body, test.helpers...)
			}
		})
	}
	// A typed ServiceTerritoryId reference in a saved class before 59. The
	// native 55-58 rows reach the field only through describe and put.
	t.Run("capacity_typed_early", func(t *testing.T) {
		apis := attempts["capacity_typed_early"]
		if strings.Join(apis, ",") != "55.0,56.0,58.0" {
			t.Fatalf("capture attempts for capacity_typed_early: %v", apis)
		}
		const class = "CapacityTypedEarly"
		source := "@IsTest private class " + class + ` {
@IsTest static void probe() {
 WorkCapacityUsage row=new WorkCapacityUsage(ServiceTerritoryId=null);
 System.assertEquals(null,row.ServiceTerritoryId);
}
}`
		for _, api := range apis {
			_, problem := runTier2SavedProbeWithShape(t, api, map[string]string{class: source}, class, "probe", plainLookupOrg)
			if problem == nil || !strings.Contains(problem.Message, "Field does not exist: ServiceTerritoryId") {
				t.Errorf("API %s: want the missing-field compile error, got %+v", api, problem)
			}
		}
	})
	if len(attempts) != len(cases)+1 {
		t.Fatalf("capture attempts %v do not match the cases", attempts)
	}
}
