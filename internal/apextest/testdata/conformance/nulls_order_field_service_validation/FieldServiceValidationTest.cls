@IsTest
private class FieldServiceValidationTest {
    private static final String PRICEBOOK_ERROR = 'The pricebook entry you selected belongs to a different pricebook than the one specified on the parent work order, or the parent work order doesn’t list a pricebook. Correct the issue and try again.';

    private static WorkOrder orderRecord;
    private static WorkOrder otherOrder;
    private static PricebookEntry firstEntry;
    private static PricebookEntry replacement;
    private static PricebookEntry foreignEntry;

    private static void prepare() {
        Product2 first = new Product2(Name='Wrench', IsActive=true);
        Product2 second = new Product2(Name='Socket', IsActive=true);
        insert new List<Product2>{first, second};
        Id standardBook = Test.getStandardPricebookId();
        firstEntry = new PricebookEntry(Pricebook2Id=standardBook, Product2Id=first.Id, UnitPrice=1, IsActive=true);
        replacement = new PricebookEntry(Pricebook2Id=standardBook, Product2Id=second.Id, UnitPrice=2, IsActive=true);
        insert new List<PricebookEntry>{firstEntry, replacement};
        Pricebook2 otherBook = new Pricebook2(Name='Service catalog', IsActive=true);
        insert otherBook;
        foreignEntry = new PricebookEntry(Pricebook2Id=otherBook.Id, Product2Id=second.Id, UnitPrice=2, IsActive=true);
        insert foreignEntry;
        orderRecord = new WorkOrder(Subject='Visit', Pricebook2Id=standardBook);
        otherOrder = new WorkOrder(Subject='Follow-up visit', Pricebook2Id=otherBook.Id);
        insert new List<WorkOrder>{orderRecord, otherOrder};
    }

    private static WorkOrderLineItem lineWithEntry(Id entryId) {
        return new WorkOrderLineItem(WorkOrderId=orderRecord.Id, PricebookEntryId=entryId, Quantity=1, UnitPrice=1);
    }

    private static void errorIs(Database.Error error, StatusCode status, String field, String message) {
        System.assertEquals(status, error.getStatusCode());
        System.assertEquals(field, String.join(error.getFields(), ','));
        System.assertEquals(message, error.getMessage());
    }

    private static void pricebookErrors(Database.SaveResult saved) {
        System.assertEquals(false, saved.isSuccess());
        System.assertEquals(2, saved.getErrors().size());
        for (Database.Error error : saved.getErrors()) {
            errorIs(error, StatusCode.FIELD_INTEGRITY_EXCEPTION, 'PricebookEntryId', PRICEBOOK_ERROR);
        }
    }

    private static DmlException atomicFailure(List<SObject> lines, Integer index, StatusCode status, String field) {
        try {
            insert as system lines;
        } catch (DmlException error) {
            System.assertEquals(1, error.getNumDml());
            System.assertEquals(index, error.getDmlIndex(0));
            System.assertEquals(String.valueOf(status), String.valueOf(error.getDmlStatusCode(0)));
            System.assertEquals(field, String.join(error.getDmlFieldNames(0), ','));
            return error;
        }
        System.assert(false, 'Expected insert to fail');
        return null;
    }

    @IsTest static void incompatiblePricebookInBatch() {
        prepare();
        List<SObject> lines = new List<SObject>{
            new WorkOrderLineItem(WorkOrderId=otherOrder.Id, PricebookEntryId=null), lineWithEntry(foreignEntry.Id)
        };
        DmlException error = atomicFailure(lines, 0, StatusCode.FIELD_INTEGRITY_EXCEPTION, 'PricebookEntryId');
        System.assertEquals(PRICEBOOK_ERROR, error.getDmlMessage(0));
        for (Database.SaveResult saved : Database.insert(lines, false, AccessLevel.SYSTEM_MODE)) {
            pricebookErrors(saved);
        }
    }

    @IsTest static void descriptionBeforePricebook() {
        prepare();
        WorkOrderLineItem invalid = lineWithEntry(foreignEntry.Id);
        invalid.Description = 'n'.repeat(33000);
        WorkOrderLineItem control = lineWithEntry(firstEntry.Id);
        control.Description = invalid.Description;
        Database.SaveResult saved = Database.insert(control, false);
        System.assertEquals(false, saved.isSuccess());
        System.assertEquals(1, saved.getErrors().size());
        Database.Error error = saved.getErrors()[0];
        System.assertEquals(StatusCode.STRING_TOO_LONG, error.getStatusCode());
        System.assertEquals('Description', String.join(error.getFields(), ','));
        System.assert(error.getMessage().startsWith('Description: data value too large: '));
        System.assert(error.getMessage().endsWith(' (max length=32000)'));
        atomicFailure(new List<SObject>{new WorkOrderLineItem(WorkOrderId=orderRecord.Id), invalid},
            1, StatusCode.STRING_TOO_LONG, 'Description');
    }

    @IsTest static void referenceBeforePricebook() {
        prepare();
        WorkOrderLineItem invalid = lineWithEntry(foreignEntry.Id);
        invalid.WorkTypeId = orderRecord.Id;
        atomicFailure(new List<SObject>{new WorkOrderLineItem(WorkOrderId=orderRecord.Id), invalid},
            1, StatusCode.FIELD_INTEGRITY_EXCEPTION, 'WorkTypeId');
    }

    private static Id productOf(WorkOrderLineItem line) {
        Id lineId = line.Id;
        return [SELECT Product2Id FROM WorkOrderLineItem WHERE Id=:lineId].Product2Id;
    }

    @IsTest static void changeOrClearPricebookEntry() {
        prepare();
        WorkOrderLineItem entryless = new WorkOrderLineItem(WorkOrderId=orderRecord.Id);
        WorkOrderLineItem replacementLine = lineWithEntry(firstEntry.Id);
        WorkOrderLineItem clearLine = lineWithEntry(firstEntry.Id);
        WorkOrderLineItem clearAllLine = lineWithEntry(firstEntry.Id);
        insert as system new List<WorkOrderLineItem>{entryless, replacementLine, clearLine, clearAllLine};
        update as system new WorkOrderLineItem(Id=entryless.Id, PricebookEntryId=firstEntry.Id);
        System.assertEquals(firstEntry.Product2Id, productOf(entryless));
        update as system new WorkOrderLineItem(Id=replacementLine.Id, PricebookEntryId=replacement.Id);
        System.assertEquals(replacement.Product2Id, productOf(replacementLine));

        Database.SaveResult saved = Database.update(new WorkOrderLineItem(Id=clearLine.Id, PricebookEntryId=null), false, AccessLevel.SYSTEM_MODE);
        System.assertEquals(false, saved.isSuccess());
        System.assertEquals(2, saved.getErrors().size());
        errorIs(saved.getErrors()[0], StatusCode.FIELD_INTEGRITY_EXCEPTION, 'Quantity',
            'You can only add a Quantity if the work order line item has a product assigned to it.');
        errorIs(saved.getErrors()[1], StatusCode.FIELD_INTEGRITY_EXCEPTION, 'UnitPrice',
            'You can only add a Unit Price if the work order line item has a product assigned to it.');
        System.assertEquals(firstEntry.Product2Id, productOf(clearLine));

        update as system new WorkOrderLineItem(Id=clearAllLine.Id, PricebookEntryId=null, Quantity=null, UnitPrice=null);
        System.assertEquals(null, productOf(clearAllLine));
    }

    @IsTest static void incompatiblePricebookOnUpdate() {
        prepare();
        WorkOrderLineItem line = lineWithEntry(firstEntry.Id);
        insert as system line;
        pricebookErrors(Database.update(new WorkOrderLineItem(Id=line.Id, PricebookEntryId=foreignEntry.Id), false, AccessLevel.SYSTEM_MODE));
        System.assertEquals(firstEntry.Product2Id, productOf(line));
    }

    @IsTest static void directProductUpdateIsRejected() {
        prepare();
        WorkOrderLineItem line = lineWithEntry(firstEntry.Id);
        insert as system line;
        for (Id productId : new List<Id>{replacement.Product2Id, null}) {
            Database.SaveResult saved = Database.update(new WorkOrderLineItem(Id=line.Id, Product2Id=productId), false, AccessLevel.SYSTEM_MODE);
            System.assertEquals(false, saved.isSuccess());
            System.assertEquals(1, saved.getErrors().size());
            errorIs(saved.getErrors()[0], StatusCode.FIELD_INTEGRITY_EXCEPTION, 'Product2Id',
                'The product cannot be set or updated.');
        }
    }

    @IsTest static void addLineToExistingWorkPlan() {
        WorkOrder parent = new WorkOrder(Subject='Visit');
        insert as system parent;
        WorkOrderLineItem line = new WorkOrderLineItem(WorkOrderId=parent.Id);
        insert as system line;
        WorkPlan plan = new WorkPlan(Name='Plan', WorkOrderId=parent.Id);
        plan.put('ParentRecordId', parent.Id);
        insert as system plan;
        System.assert(Database.update(new WorkPlan(Id=plan.Id, WorkOrderLineItemId=line.Id), false, AccessLevel.SYSTEM_MODE).isSuccess());
    }

    @IsTest static void conflictingWorkPlanParents() {
        WorkOrder parent = new WorkOrder(Subject='Visit');
        WorkOrder other = new WorkOrder(Subject='Follow-up');
        insert as system new List<WorkOrder>{parent, other};
        WorkOrderLineItem line = new WorkOrderLineItem(WorkOrderId=parent.Id);
        insert as system line;
        WorkPlan plan = new WorkPlan(Name='Plan', WorkOrderId=other.Id, WorkOrderLineItemId=line.Id);
        plan.put('ParentRecordId', parent.Id);
        Database.SaveResult saved = Database.insert(plan, false, AccessLevel.SYSTEM_MODE);
        System.assertEquals(false, saved.isSuccess());
        System.assertEquals(2, saved.getErrors().size());
        errorIs(saved.getErrors()[0], StatusCode.FIELD_INTEGRITY_EXCEPTION, 'WorkOrderId',
            'Select the same work order in the Parent Record and Work Order fields');
        errorIs(saved.getErrors()[1], StatusCode.FIELD_INTEGRITY_EXCEPTION, 'WorkOrderLineItemId',
            'Leave the Work Order Line Item field blank');
    }

    @IsTest static void explicitNullProduct() {
        WorkOrder parent = new WorkOrder(Subject='Visit');
        insert parent;
        System.assert(Database.insert(new WorkOrderLineItem(WorkOrderId=parent.Id, Product2Id=null), false).isSuccess());
    }

    @IsTest static void inferWorkPlanParent() {
        WorkOrder parent = new WorkOrder(Subject='Visit');
        insert parent;
        WorkOrderLineItem line = new WorkOrderLineItem(WorkOrderId=parent.Id);
        insert line;
        System.assert(Database.insert(new WorkPlan(Name='Order plan', WorkOrderId=parent.Id), false).isSuccess());
        System.assert(Database.insert(new WorkPlan(Name='Line plan', WorkOrderLineItemId=line.Id), false).isSuccess());
    }

    @IsTest static void assignmentWithoutAppointment() {
        ServiceResource resource = new ServiceResource(Name='Technician', ResourceType='T',
            RelatedRecordId=UserInfo.getUserId(), IsActive=true);
        insert resource;
        Database.SaveResult saved = Database.insert(new AssignedResource(ServiceResourceId=resource.Id), false);
        System.assertEquals(false, saved.isSuccess());
        System.assertEquals(1, saved.getErrors().size());
        errorIs(saved.getErrors()[0], StatusCode.INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY, '',
            'insufficient access rights on cross-reference id');
    }

    @IsTest static void technicianWithoutRelatedRecord() {
        Database.SaveResult saved = Database.insert(new ServiceResource(Name='Technician', ResourceType='T', RelatedRecordId=null), false);
        System.assertEquals(false, saved.isSuccess());
        System.assertEquals(2, saved.getErrors().size());
        errorIs(saved.getErrors()[0], StatusCode.REQUIRED_FIELD_MISSING, 'RelatedRecordId', 'Required fields are missing: [RelatedRecordId]');
        errorIs(saved.getErrors()[1], StatusCode.REQUIRED_FIELD_MISSING, 'ServiceCrewId', 'Required fields are missing: [ServiceCrewId]');
    }

    @IsTest static void warrantyWithoutCoverage() {
        WarrantyTerm term = new WarrantyTerm(WarrantyTermName='Standard warranty',
            EffectiveStartDate='Purchase Date', WarrantyDuration=1, WarrantyType='Standard', WarrantyUnitOfTime='Years');
        insert term;
        Database.SaveResult saved = Database.insert(new ProductWarrantyTerm(WarrantyTermId=term.Id), false);
        System.assertEquals(false, saved.isSuccess());
        System.assertEquals(2, saved.getErrors().size());
        String message = 'Select either Covered Product or Covered Product Family.';
        errorIs(saved.getErrors()[0], StatusCode.UNKNOWN_EXCEPTION, 'CoveredProductId', message);
        errorIs(saved.getErrors()[1], StatusCode.UNKNOWN_EXCEPTION, 'CoveredProductFamily', message);
    }
}
