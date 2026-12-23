@IsTest
public without sharing class RequestWriter {
    public static void assignParent() {
        SObject child = DevopsRequestInfo.SObjectType.newSObject(null, true);
        child.put('ParentRequestInfoId', null);
    }
}
