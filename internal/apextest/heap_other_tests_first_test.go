package apextest

import (
	"strings"
	"testing"
)

const heapOtherTestsFirst = `@IsTest
private class KnHeap {
    private static List<Object> held = new List<Object>();

    // The names of a record's fields as Apex gets them, and the record.
    private static void hold(SObject record) {
        List<String> names = new List<String>();
        for (String name : record.getPopulatedFieldsAsMap().keySet()) {
            names.add(name);
        }
        held.add(names);
        held.add(record);
    }

    private static KnVisit__c visit() {
        KnVisit__c v = (KnVisit__c) KnVisit__c.SObjectType.newSObject(null, true);
        v.put('NAME', 'one');
        v.put('place__latitude__s', 1.5);
        v.put('PLACE__LONGITUDE__S', 2.5);
        return v;
    }

    private static void defaults() {
        for (Integer i = 0; i < 3; i++) {
            hold(visit());
        }
    }

    private static List<KnVisit__c> saved() {
        KnSite__c site = new KnSite__c(Name = 'Site', Mood__c = 'Good');
        insert as system site;
        List<KnVisit__c> rows = new List<KnVisit__c>{ visit(), visit(), visit() };
        for (KnVisit__c row : rows) {
            row.put('site__C', site.Id);
        }
        insert as system rows;
        return rows;
    }

    private static void inserted() {
        for (KnVisit__c row : saved()) {
            hold(row);
        }
    }

    private static void queried() {
        saved();
        for (SObject row : [SELECT name, KIND__c, Place__Latitude__s, Place__Longitude__s FROM KnVisit__c WITH SYSTEM_MODE]) {
            hold(row);
        }
        for (SObject row : Database.query('SELECT NAME, kind__c, Place__Latitude__s FROM KnVisit__c', AccessLevel.SYSTEM_MODE)) {
            hold(row);
        }
    }

    private static void parents() {
        saved();
        for (SObject row : Database.query('SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name FROM KnVisit__c', AccessLevel.SYSTEM_MODE)) {
            hold(row);
            hold(row.getSObject('site__r'));
        }
    }

    // The alias of a label on a parent is a field of the row.
    private static void labels() {
        saved();
        for (SObject row : Database.query('SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name FROM KnVisit__c', AccessLevel.SYSTEM_MODE)) {
            hold(row);
            hold(row.getSObject('Site__r'));
        }
    }

    @IsTest
    static void aAsksFirst() {
        defaults();
        inserted();
        queried();
        parents();
        labels();
    }

    @IsTest
    static void bDefaults() {
        defaults();
        System.assert(false, 'H|' + Limits.getHeapSize());
    }

    @IsTest
    static void cInserted() {
        inserted();
        System.assert(false, 'H|' + Limits.getHeapSize());
    }

    @IsTest
    static void dQueried() {
        queried();
        System.assert(false, 'H|' + Limits.getHeapSize());
    }

    @IsTest
    static void eParents() {
        parents();
        System.assert(false, 'H|' + Limits.getHeapSize());
    }

    @IsTest
    static void fLabels() {
        labels();
        System.assert(false, 'H|' + Limits.getHeapSize());
    }
}
`

func heapVisitObjects(siteFields string) map[string]string {
	object := func(fields string) string {
		return `<?xml version="1.0" encoding="UTF-8"?><CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Kn</label><pluralLabel>Kns</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel>` + fields + `</CustomObject>`
	}
	pick := func(name string) string {
		return `<fields><fullName>` + name + `</fullName><label>` + name + `</label><type>Picklist</type><valueSet><valueSetDefinition><sorted>false</sorted><value><fullName>Word</fullName><default>true</default><label>Word</label></value><value><fullName>Good</fullName><default>false</default><label>So Good</label></value></valueSetDefinition></valueSet></fields>`
	}
	return map[string]string{
		"force-app/main/default/objects/KnSite__c/KnSite__c.object-meta.xml": object(pick("Mood__c") + siteFields),
		"force-app/main/default/objects/KnVisit__c/KnVisit__c.object-meta.xml": object(
			`<fields><fullName>Site__c</fullName><label>Site</label><type>Lookup</type><referenceTo>KnSite__c</referenceTo><relationshipName>Visits</relationshipName></fields>` +
				`<fields><fullName>Place__c</fullName><label>Place</label><type>Location</type><scale>5</scale><displayLocationInDecimal>true</displayLocationInDecimal></fields>` +
				pick("Kind__c")),
	}
}

// What the tests of a run share must not show in Apex. A heap reading counts a
// text once for all that hold the same one, so a name that another test has
// asked for has to come with the bytes it would have without that test.
//
// The saves and queries run in system mode: from API 67.0 on the default is user
// mode, and the fields of this project carry no field access.
//
// Keep the local baselines for defaults, inserts and direct fields. The
// parent queries have different starting heaps across orgs. Their growth
// is checked separately in TestParentQueryHeapNativeConformance.
func TestHeapReadingDoesNotDependOnEarlierTests(t *testing.T) {
	files := heapVisitObjects("")
	methods := []string{"bDefaults", "cInserted", "dQueried", "eParents", "fLabels"}
	for api, want := range map[string][]string{
		"62.0": {"1080", "1143", "1516"},
		"67.0": {"1085", "1148", "1521"},
	} {
		t.Run(api, func(t *testing.T) {
			// Every run has a project and with it a schema of its own.
			read := func(filter string) map[string]string {
				index := flowRefsIndex(t, api, map[string]string{"KnHeap": heapOtherTestsFirst}, files)
				readings := map[string]string{}
				for _, suite := range Run(index, Options{SelectedClasses: []string{"KnHeap"}, Filter: filter, NoDiskCache: true, Parallelism: 1}).Suites {
					for _, test := range suite.Cases {
						if test.Problem == nil {
							readings[test.MethodName] = "passed"
							continue
						}
						if reading := heapReading.FindStringSubmatch(test.Problem.Message); reading != nil && strings.Contains(test.Problem.Message, "H|") {
							readings[test.MethodName] = reading[1]
						} else {
							t.Fatalf("%s: %s", test.MethodName, test.Problem.Message)
						}
					}
				}
				return readings
			}
			together := read("")
			if len(together) != len(methods)+1 || together["aAsksFirst"] != "passed" {
				t.Fatalf("readings = %v", together)
			}
			for i, method := range methods {
				alone := read("KnHeap." + method)
				if len(alone) != 1 || alone[method] == "" {
					t.Fatalf("%s alone: %v", method, alone)
				}
				if alone[method] == "passed" || alone[method] != together[method] {
					t.Errorf("%s reads %s alone and %s after other tests", method, alone[method], together[method])
				}
				if i < len(want) && alone[method] != want[i] {
					t.Errorf("%s reads %s bytes, want %s", method, alone[method], want[i])
				}
			}
		})
	}
}
