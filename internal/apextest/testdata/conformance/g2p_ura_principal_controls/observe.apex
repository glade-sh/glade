Id rid = [SELECT Id FROM Account WHERE Name='Oriole named access marker' LIMIT 1].Id;
Id inactive = [SELECT Id FROM User WHERE LastName='OrioleDormantPrincipal' AND IsActive=false LIMIT 1].Id;
List<String> parts = new List<String>();
for (Id uid : new List<Id>{UserInfo.getUserId(), inactive}) {
    try {
        List<UserRecordAccess> rows = [SELECT RecordId, HasReadAccess, HasEditAccess FROM UserRecordAccess WHERE UserId=:uid AND RecordId=:rid];
        String entry = String.valueOf(rows.size());
        for (UserRecordAccess row : rows) {
            entry += '/' + row.HasReadAccess + '/' + row.HasEditAccess;
        }
        parts.add(entry);
    } catch (Exception ex) {
        parts.add(ex.getTypeName() + ': ' + ex.getMessage());
    }
}
