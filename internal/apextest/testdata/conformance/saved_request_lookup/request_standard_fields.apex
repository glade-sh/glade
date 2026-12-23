SObject root = DevopsRequestInfo.SObjectType.newSObject(null, true);
insert new List<SObject>{root};
Id rootId = root.Id;
List<SObject> selected = Database.query(
    'SELECT FIELDS(STANDARD) FROM DevopsRequestInfo WHERE Id = :rootId LIMIT 1'
);
String outcome;
try {
    Object value = selected[0].get('ParentRequestInfoId');
    outcome = value == null ? 'null' : 'non-null';
} catch (SObjectException error) {
    outcome = error.getTypeName();
}
