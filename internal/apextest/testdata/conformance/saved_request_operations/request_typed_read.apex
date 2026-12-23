@IsTest
private without sharing class request_typed_read {
    @IsTest
    static void probe() {
        String outcome;
        try {
            SObject parent = DevopsRequestInfo.SObjectType.newSObject(null, true);
            insert new List<SObject>{parent};
            Id parentId = parent.Id;
            DevopsRequestInfo child = new DevopsRequestInfo();
            child.put('ParentRequestInfoId', parentId);
            outcome = child.ParentRequestInfoId == parentId ? 'equal' : 'unequal';
        } catch (Exception ex) {
            outcome = ex.getTypeName();
        }
        System.assertEquals('equal', outcome);
    }
}
