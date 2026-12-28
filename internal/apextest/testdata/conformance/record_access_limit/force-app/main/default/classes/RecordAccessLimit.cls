@IsTest private class RecordAccessLimit {
    static String read(List<Id> ids, String mode) {
        Id actor = UserInfo.getUserId();
        try {
            List<UserRecordAccess> access;
            if (mode == 'static') {
                access = [SELECT RecordId, HasReadAccess FROM UserRecordAccess WHERE UserId = :actor AND RecordId IN :ids];
            } else {
                String soql = 'SELECT RecordId, MaxAccessLevel FROM UserRecordAccess WHERE RecordId IN :ids AND UserId = :actor';
                if (mode == 'limit') soql += ' LIMIT 1';
                access = Database.query(soql);
            }
            return String.valueOf(access.size());
        } catch (Exception e) {
            return e.getTypeName() + ' ' + e.getMessage();
        }
    }
    @IsTest static void own() { sizes(); }
    @IsTest static void standard() {
        String contact = String.valueOf(Crypto.getRandomLong()) + '@example.invalid';
        User reader = new User(ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id,
            Username=contact, Email=contact, LastName='Boundary', Alias='boundary',
            TimeZoneSidKey='America/Los_Angeles', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
        Database.insert(reader, AccessLevel.SYSTEM_MODE);
        System.runAs(reader) { sizes(); }
    }
    static void sizes() {
        List<Account> rows = new List<Account>();
        for (Integer i=0; i<202; i++) rows.add(new Account(Name='Boundary '+i));
        Database.insert(rows, AccessLevel.SYSTEM_MODE);
        List<String> out = new List<String>();
        List<Id> ids = new List<Id>();
        for (Account record : rows) {
            ids.add(record.Id);
            if (ids.size() < 199) continue;
            out.add(ids.size()+'='+read(ids,'static')+'/'+read(ids,'dynamic'));
            if (ids.size() == 200) {
                ids.add(ids[0]);
                out.add('duplicate='+read(ids,'static')+'/'+read(ids,'dynamic'));
                ids.remove(200);
            }
        }
        out.add('limit='+read(ids,'limit'));
        System.assert(false, 'sizes '+String.join(out,';'));
    }
}
