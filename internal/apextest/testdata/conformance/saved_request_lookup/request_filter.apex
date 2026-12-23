SObject root = DevopsRequestInfo.SObjectType.newSObject(null, true);
insert new List<SObject>{root};
Id rootId = root.Id;
String outcome;
try {
    List<SObject> selected = Database.query(
        'SELECT Id FROM DevopsRequestInfo WHERE Id = :rootId AND ParentRequestInfoId = null'
    );
    outcome = String.valueOf(selected.size());
} catch (QueryException error) {
    outcome = error.getTypeName();
}
