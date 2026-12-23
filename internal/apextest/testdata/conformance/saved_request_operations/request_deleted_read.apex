@IsTest
private without sharing class request_deleted_read {
    @IsTest
    static void probe() {
        String outcome;
        try {
            SObject parent = DevopsRequestInfo.SObjectType.newSObject(null, true);
            insert new List<SObject>{parent};
            Id parentId = parent.Id;
            delete parent;
            List<SObject> found = Database.query(
                'SELECT Id, ParentRequestInfoId FROM DevopsRequestInfo WHERE Id = :parentId ALL ROWS'
            );
            outcome = String.valueOf(found.size());
        } catch (Exception ex) {
            outcome = ex.getTypeName();
        }
        System.assertEquals('1', outcome);
    }
}
