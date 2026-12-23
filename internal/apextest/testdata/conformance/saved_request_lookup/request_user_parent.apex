SObject child = new DevopsRequestInfo(ParentRequestInfoId = UserInfo.getUserId());
String outcome;
try {
    insert new List<SObject>{child};
    outcome = 'inserted';
} catch (DmlException error) {
    outcome = String.valueOf(error.getDmlType(0));
} catch (Exception error) {
    outcome = error.getTypeName();
}
