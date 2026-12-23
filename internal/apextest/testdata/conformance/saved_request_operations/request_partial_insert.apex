@IsTest
private without sharing class request_partial_insert {
    @IsTest
    static void probe() {
        String outcome;
        try {
            SObject child = DevopsRequestInfo.SObjectType.newSObject(null, true);
            child.put('ParentRequestInfoId', null);
            Database.SaveResult sr = Database.insert(child, false);
            outcome = sr.isSuccess() ? 'inserted' : String.valueOf(sr.getErrors()[0].getStatusCode());
        } catch (Exception ex) {
            outcome = ex.getTypeName();
        }
        System.assertEquals('INVALID_FIELD_FOR_INSERT_UPDATE', outcome);
    }
}
