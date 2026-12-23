@IsTest
private without sharing class request_dynamic_get {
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
            outcome += child.get('ParentRequestInfoId') == parentId ? ':equal' : ':unequal';
        } catch (DmlException ex) {
            outcome += ':' + ex.getTypeName() + ':' + String.valueOf(ex.getDmlType(0));
        } catch (Exception ex) {
            outcome += ':' + ex.getTypeName();
        }
        System.assertEquals('assigned:System.SObjectException', outcome);
    }
}
