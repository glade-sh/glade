SObject child = new DevopsRequestInfo(ParentRequestInfoId = null);
String outcome;
try {
    Object value = child.get('ParentRequestInfoId');
    outcome = value == null ? 'null' : 'non-null';
} catch (SObjectException error) {
    outcome = error.getTypeName();
}
