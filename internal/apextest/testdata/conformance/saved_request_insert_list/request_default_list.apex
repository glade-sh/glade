@IsTest
private without sharing class request_default_list {
    @IsTest
    static void probe() {
        String outcome = 'start';
        try {
            SObject parent = DevopsRequestInfo.SObjectType.newSObject(null, true);
            insert new List<SObject>{parent};
            Id parentId = parent.Id;
            SObject child = DevopsRequestInfo.SObjectType.newSObject(null, true);
            child.put('ParentRequestInfoId', parentId);
            outcome = 'assigned';
            List<Database.SaveResult> srs = Database.insert(new List<SObject>{child});
            outcome += srs[0].isSuccess() ? ':inserted' : ':' + String.valueOf(srs[0].getErrors()[0].getStatusCode());
        } catch (DmlException ex) {
            outcome += ':' + ex.getTypeName() + ':' + String.valueOf(ex.getDmlType(0));
        } catch (Exception ex) {
            outcome += ':' + ex.getTypeName();
        }
        System.assertEquals('assigned:inserted', outcome);
    }
}
