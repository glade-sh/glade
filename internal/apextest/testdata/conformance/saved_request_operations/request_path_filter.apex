@IsTest
private without sharing class request_path_filter {
    @IsTest
    static void probe() {
        String outcome;
        try {
            SObject parent = DevopsRequestInfo.SObjectType.newSObject(null, true);
            insert new List<SObject>{parent};
            Id parentId = parent.Id;
            List<SObject> found = Database.query(
                'SELECT Id, ParentRequestInfoId FROM DevopsRequestInfo ' +
                'WHERE Id = :parentId AND ParentRequestInfo.Id = null'
            );
            outcome = String.valueOf(found.size());
        } catch (Exception ex) {
            outcome = ex.getTypeName();
        }
        System.assertEquals('1', outcome);
    }
}
