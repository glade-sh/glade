Account record = new Account(Name='Oriole gate observation');
insert record;
Id uid = UserInfo.getUserId();
Id rid = record.Id;
List<String> observations = new List<String>();
for (String projection : new List<String>{'RecordId, HasReadAccess, HasEditAccess', 'RecordId, HasTransferAccess', 'RecordId, MaxAccessLevel'}) {
    String query = 'SELECT ' + projection + ' FROM UserRecordAccess WHERE UserId = :uid AND RecordId = :rid';
    for (AccessLevel mode : new List<AccessLevel>{AccessLevel.USER_MODE, AccessLevel.SYSTEM_MODE}) {
        try {
            Integer count = Database.getQueryLocator(query, mode) == null ? 0 : 1;
            observations.add(String.valueOf(count));
        } catch (Exception ex) {
            observations.add(ex.getTypeName() + ': ' + ex.getMessage());
        }
    }
}
System.assert(false, 'ORIOLE|' + String.join(observations, '|'));
