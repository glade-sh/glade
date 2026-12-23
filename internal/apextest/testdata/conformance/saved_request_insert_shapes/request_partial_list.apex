@IsTest
private without sharing class request_partial_list {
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
            Database.SaveResult sr = Database.insert(new List<SObject>{child}, false)[0];
            outcome += sr.isSuccess() ? ':inserted' : ':' + String.valueOf(sr.getErrors()[0].getStatusCode());
        } catch (DmlException ex) {
            outcome += ':' + ex.getTypeName() + ':' + String.valueOf(ex.getDmlType(0));
        } catch (Exception ex) {
            outcome += ':' + ex.getTypeName();
        }
        System.assertEquals('assigned:INVALID_FIELD_FOR_INSERT_UPDATE', outcome);
    }
}
