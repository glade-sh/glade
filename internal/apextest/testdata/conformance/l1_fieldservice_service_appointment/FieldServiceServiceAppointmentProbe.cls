@IsTest
private class FieldServiceServiceAppointmentProbe {

    @IsTest static void missingParent() {
        observe(Database.insert(new ServiceAppointment(ParentRecordId=null), false));
    }

    @IsTest static void missingBundle() {
        WorkOrder orderRecord = new WorkOrder(Subject='Parent work order');
        insert orderRecord;
        ServiceAppointment ordinary = new ServiceAppointment(ParentRecordId=orderRecord.Id);
        insert ordinary;
        observe(Database.insert(new ServiceAppointment(ParentRecordId=orderRecord.Id,
            RelatedBundleId=ordinary.Id), false));
    }

    @IsTest static void relatedBundleRequiresMembershipOnListInsert() {
        WorkOrder orderRecord = new WorkOrder(Subject='Parent work order');
        insert orderRecord;
        List<ServiceAppointment> bundles = new List<ServiceAppointment>{
            new ServiceAppointment(ParentRecordId=orderRecord.Id, IsBundle=true, IsManuallyBundled=true),
            new ServiceAppointment(ParentRecordId=orderRecord.Id, IsBundle=true, IsManuallyBundled=true)
        };
        insert bundles;
        try {
            insert as system new List<ServiceAppointment>{
                new ServiceAppointment(ParentRecordId=orderRecord.Id),
                new ServiceAppointment(ParentRecordId=orderRecord.Id, RelatedBundleId=bundles[0].Id),
                new ServiceAppointment(ParentRecordId=orderRecord.Id, RelatedBundleId=bundles[1].Id)
            };
        } catch (DmlException error) {
            System.assertEquals(1, error.getDmlIndex(0));
            System.assert(false, 'DML|' + JSON.serialize(new List<String>{
                String.valueOf(error.getDmlType(0)), error.getDmlMessage(0),
                String.join(error.getDmlFieldNames(0), ',')
            }));
        }
    }

    @IsTest static void memberCanLinkToBundle() {
        WorkOrder orderRecord = new WorkOrder(Subject='Parent work order');
        insert orderRecord;
        ServiceAppointment bundle = new ServiceAppointment(ParentRecordId=orderRecord.Id,
            IsBundle=true, IsManuallyBundled=true);
        insert bundle;
        insert as system new ServiceAppointment(ParentRecordId=orderRecord.Id,
            RelatedBundleId=bundle.Id, IsBundleMember=true);
    }

    private static void observe(Database.SaveResult result) {
        if (result.isSuccess()) return;
        System.assertEquals(1, result.getErrors().size());
        Database.Error error = result.getErrors()[0];
        System.assert(false, 'DML|' + JSON.serialize(new List<String>{
            String.valueOf(error.getStatusCode()), error.getMessage(), String.join(error.getFields(), ',')
        }));
    }
}
