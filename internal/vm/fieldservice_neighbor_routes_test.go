package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// R5G3-8
func TestFieldServiceNeighborAppointmentBundle(t *testing.T) {
	runFieldServiceNeighborApex(t, `
WorkOrder orderRecord = new WorkOrder(Subject='Bundle parent');
insert as system orderRecord;
ServiceAppointment ordinary = new ServiceAppointment(ParentRecordId=orderRecord.Id);
ServiceAppointment member = new ServiceAppointment(ParentRecordId=orderRecord.Id);
insert as system new List<ServiceAppointment>{ordinary, member};
Database.SaveResult omitted = Database.update(
    new ServiceAppointment(Id=member.Id, RelatedBundleId=ordinary.Id), false, AccessLevel.SYSTEM_MODE);
System.assertEquals('INVALID_FIELD', String.valueOf(omitted.getErrors()[0].getStatusCode()));
System.assertEquals('IsBundle', String.join(omitted.getErrors()[0].getFields(), ','));
System.assertEquals('A bundle member service appointment must include a reference to a bundle.', omitted.getErrors()[0].getMessage());
Database.SaveResult specified = Database.update(
    new ServiceAppointment(Id=member.Id, RelatedBundleId=ordinary.Id, IsBundleMember=true), false, AccessLevel.SYSTEM_MODE);
System.assertEquals('INVALID_FIELD', String.valueOf(specified.getErrors()[0].getStatusCode()));
System.assertEquals('RelatedBundleId', String.join(specified.getErrors()[0].getFields(), ','));
System.assertEquals('Reference a service appointment that’s a bundle service appointment.', specified.getErrors()[0].getMessage());
`, true)
}

// R5G3-9
func TestFieldServiceNeighborCrewActivation(t *testing.T) {
	runFieldServiceNeighborApex(t, `
ServiceCrew crew = new ServiceCrew(Name='Crew', CrewSize=1);
insert as system crew;
ServiceResource technician = new ServiceResource(Name='Technician', ResourceType='T',
    IsActive=true, RelatedRecordId=UserInfo.getUserId());
insert as system technician;
Datetime now = System.now();
ServiceCrewMember member = new ServiceCrewMember(ServiceCrewId=crew.Id, ServiceResourceId=technician.Id,
    StartDate=now.addDays(-1), EndDate=now.addDays(1));
insert as system member;
Savepoint activeMember = Database.setSavepoint();
System.assert(Database.insert(new ServiceResource(Name='Crew resource', ResourceType='C',
    IsActive=true, ServiceCrewId=crew.Id), false, AccessLevel.SYSTEM_MODE).isSuccess());
Database.rollback(activeMember);
delete as system member;
Database.SaveResult deleted = Database.insert(new ServiceResource(Name='Crew resource', ResourceType='C',
    IsActive=true, ServiceCrewId=crew.Id), false, AccessLevel.SYSTEM_MODE);
System.assertEquals('INVALID_FIELD', String.valueOf(deleted.getErrors()[0].getStatusCode()));
System.assertEquals('IsActive', String.join(deleted.getErrors()[0].getFields(), ','));
System.assertEquals('The Service Resource can\'t be activated because its related Service Crew has no active Service Crew Members.',
    deleted.getErrors()[0].getMessage());
Database.SaveResult dispatcher = Database.insert(new ServiceResource(Name='Dispatcher', ResourceType='D',
    IsActive=true, RelatedRecordId=UserInfo.getUserId()), false, AccessLevel.SYSTEM_MODE);
System.assertEquals('INVALID_FIELD', String.valueOf(dispatcher.getErrors()[0].getStatusCode()));
System.assertEquals('RelatedRecordId', String.join(dispatcher.getErrors()[0].getFields(), ','));
System.assertEquals('Only users with the "Field Service Dispatcher" user permission can be dispatchers. Contact your Salesforce admin for help.',
    dispatcher.getErrors()[0].getMessage());
`, true)
}

// R5G3-11
func TestFieldServiceNeighborResourceRequiredFields(t *testing.T) {
	runFieldServiceNeighborApex(t, `
ServiceResource technician = new ServiceResource(Name='Technician', ResourceType='T', RelatedRecordId=UserInfo.getUserId());
insert as system technician;
Database.SaveResult cleared = Database.update(new ServiceResource(Id=technician.Id, RelatedRecordId=null),
    false, AccessLevel.SYSTEM_MODE);
List<Database.Error> errors = cleared.getErrors();
System.assertEquals(2, errors.size());
System.assertEquals('REQUIRED_FIELD_MISSING', String.valueOf(errors[0].getStatusCode()));
System.assertEquals('RelatedRecordId', String.join(errors[0].getFields(), ','));
System.assertEquals('Required fields are missing: [RelatedRecordId]', errors[0].getMessage());
System.assertEquals('REQUIRED_FIELD_MISSING', String.valueOf(errors[1].getStatusCode()));
System.assertEquals('ServiceCrewId', String.join(errors[1].getFields(), ','));
System.assertEquals('Required fields are missing: [ServiceCrewId]', errors[1].getMessage());
`, true)
}

// R5G3-15
func TestFieldServiceNeighborMaintenanceRecurrence(t *testing.T) {
	runFieldServiceNeighborApex(t, `
Date start = Date.today().addDays(1);
MaintenancePlan plan = new MaintenancePlan(MaintenancePlanTitle='Maintenance', StartDate=start,
    NextSuggestedMaintenanceDate=start, GenerationTimeframe=1, GenerationTimeframeType='Months');
insert as system plan;
Account customer = new Account(Name='Customer');
insert as system customer;
Asset asset = new Asset(Name='Asset', AccountId=customer.Id);
insert as system asset;
MaintenanceAsset item = new MaintenanceAsset(MaintenancePlanId=plan.Id, AssetId=asset.Id);
insert as system item;
RecordsetFilterCriteria filter = new RecordsetFilterCriteria(Name='Installed assets',
    SourceObject='MaintenanceWorkRule', FilteredObject='Asset');
insert as system filter;
insert as system new RecordsetFilterCriteriaRule(RecordsetFilterCriteriaId=filter.Id,
    Index=1, CriteriaField='Asset.Status', Value='Installed');
filter.IsActive = true;
update as system filter;
List<Database.SaveResult> rows = Database.insert(new List<MaintenanceWorkRule>{
    new MaintenanceWorkRule(Title='Whitespace', SortOrder=1, Type='Calendar',
        ParentMaintenancePlanId=plan.Id, RecurrencePattern='   '),
    new MaintenanceWorkRule(Title='Calendar filter', SortOrder=2, Type='Calendar',
        ParentMaintenanceRecordId=item.Id, RecordsetFilterCriteriaId=filter.Id),
    new MaintenanceWorkRule(Title='Criteria plan', SortOrder=3, Type='CriteriaValue',
        ParentMaintenancePlanId=plan.Id)
}, false, AccessLevel.SYSTEM_MODE);
System.assertEquals('RecurrencePattern', String.join(rows[0].getErrors()[0].getFields(), ','));
System.assertEquals('Define a recurrence pattern.', rows[0].getErrors()[0].getMessage());
System.assertEquals('RecurrencePattern,RecordsetFilterCriteriaId', String.join(rows[1].getErrors()[0].getFields(), ','));
System.assertEquals('You can’t use recordset filter criteria for a calendar based work rule. To continue, remove the recordset filter criteria.',
    rows[1].getErrors()[0].getMessage());
System.assertEquals(2, rows[2].getErrors().size());
System.assertEquals('RecordsetFilterCriteriaId', String.join(rows[2].getErrors()[0].getFields(), ','));
System.assertEquals('Select a recordset filter criteria.', rows[2].getErrors()[0].getMessage());
System.assertEquals('ParentMaintenancePlanId', String.join(rows[2].getErrors()[1].getFields(), ','));
System.assertEquals('Associate a recordset filter criteria with a maintenance asset, not a maintenance plan.',
    rows[2].getErrors()[1].getMessage());
for (Database.SaveResult row : rows) {
    for (Database.Error error : row.getErrors()) {
        System.assertEquals('INVALID_FIELD', String.valueOf(error.getStatusCode()));
    }
}
`, true)
}

// R5G3-23
func TestFieldServiceNeighborShiftUpsert(t *testing.T) {
	runFieldServiceNeighborApex(t, `
Datetime now = System.now();
List<Database.UpsertResult> rows = Database.upsert(new List<Shift>{new Shift(StartTime=now, EndTime=now)}, false);
System.assertEquals(1, rows[0].getErrors().size());
System.assertEquals('FIELD_INTEGRITY_EXCEPTION', String.valueOf(rows[0].getErrors()[0].getStatusCode()));
System.assertEquals('EndTime', String.join(rows[0].getErrors()[0].getFields(), ','));
System.assertEquals('The End Time must be later than the Start Time.', rows[0].getErrors()[0].getMessage());
`, true)
}

// R5G3-23
func TestFieldServiceNeighborWorkOrderLineUpsert(t *testing.T) {
	runFieldServiceNeighborApex(t, `
Pricebook2 book = [SELECT Id FROM Pricebook2 WHERE IsStandard=true LIMIT 1];
Id standardBook = book.Id;
Product2 product = new Product2(Name='Filter', IsActive=true);
insert product;
insert new PricebookEntry(Pricebook2Id=standardBook, Product2Id=product.Id, UnitPrice=10, IsActive=true);
Pricebook2 alternateBook = new Pricebook2(Name='Alternate', IsActive=true);
insert alternateBook;
PricebookEntry alternate = new PricebookEntry(Pricebook2Id=alternateBook.Id, Product2Id=product.Id, UnitPrice=20, IsActive=true);
insert alternate;
WorkOrder orderRecord = new WorkOrder(Subject='Maintenance', Pricebook2Id=standardBook);
insert orderRecord;
System.assert(Database.upsert(new WorkOrderLineItem(WorkOrderId=orderRecord.Id), false).isSuccess());
List<Database.UpsertResult> rows = Database.upsert(new List<WorkOrderLineItem>{
    new WorkOrderLineItem(WorkOrderId=orderRecord.Id),
    new WorkOrderLineItem(WorkOrderId=orderRecord.Id, PricebookEntryId=alternate.Id)
}, false);
for (Database.UpsertResult row : rows) {
    System.assertEquals(false, row.isSuccess());
    System.assertEquals(2, row.getErrors().size());
    for (Database.Error error : row.getErrors()) {
        System.assertEquals('FIELD_INTEGRITY_EXCEPTION', String.valueOf(error.getStatusCode()));
        System.assertEquals('PricebookEntryId', String.join(error.getFields(), ','));
    }
}
`, false)
}

func runFieldServiceNeighborApex(t *testing.T, source string, testContext bool) {
	t.Helper()
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = api
			org.Features = []string{"FieldService"}
			for _, name := range []string{
				"Account", "Asset", "MaintenanceAsset", "MaintenancePlan", "MaintenanceWorkRule",
				"Pricebook2", "PricebookEntry", "Product2", "RecordsetFilterCriteria", "RecordsetFilterCriteriaRule",
				"ServiceAppointment", "ServiceCrew", "ServiceCrewMember", "ServiceResource", "Shift", "WorkOrder", "WorkOrderLineItem",
			} {
				storage.EnsureStandardObject(&org, name)
			}
			storage.EnsureDeterministicPlatformData(&org)
			if !testContext {
				pricebooks := org.Objects["Pricebook2"]
				const standardID storage.ID = "01s000000000001"
				pricebooks.PutRecord(standardID, storage.Record{ID: standardID, Object: "Pricebook2", Fields: map[string]storage.Value{
					"Name":       storage.StringValue("Standard Price Book"),
					"IsStandard": storage.BooleanValue(true),
					"IsActive":   storage.BooleanValue(true),
				}})
				org.Objects["Pricebook2"] = pricebooks
			}
			machine := New(nil)
			machine.SetOrg(&org)
			machine.SetCurrentUser(org.Objects["User"].Records[storage.DefaultUserID])
			if testContext {
				machine.EnableTestContext()
			}
			program, err := CompileAnonymousWithOptions(strings.TrimSpace(source), CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
