SObject child = DevopsRequestInfo.SObjectType.newSObject(null, true);
String outcome;
try {
    child.put('ParentRequestInfoId', 'invalid');
    insert new List<SObject>{child};
    Set<Id> childIds = new Set<Id>{child.Id};
    List<SObject> stored = Database.query(
        'SELECT Id, ParentRequestInfoId FROM DevopsRequestInfo WHERE Id IN :childIds'
    );
    outcome = String.valueOf(stored[0].get('ParentRequestInfoId'));
} catch (Exception error) {
    outcome = error.getTypeName();
}
