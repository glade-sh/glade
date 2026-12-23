@IsTest
private with sharing class request_sharing_helper {
    private class Writer {
        public void assignParent() {
            SObject child = DevopsRequestInfo.SObjectType.newSObject(null, true);
            child.put('ParentRequestInfoId', null);
        }
    }

    @IsTest
    static void probe() {
        String outcome;
        try {
            new Writer().assignParent();
            outcome = 'accepted';
        } catch (Exception ex) {
            outcome = ex.getTypeName();
        }
        System.assertEquals('accepted', outcome);
    }
}
