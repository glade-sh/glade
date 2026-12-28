@IsTest private class AccessOverflow {
    static String query(String filter, List<Id> ids, List<Id> small) {
        Id actor = UserInfo.getUserId(), one = small[0];
        try {
            List<UserRecordAccess> rows = Database.query(
                'SELECT RecordId, HasReadAccess FROM UserRecordAccess WHERE UserId = :actor AND ' + filter);
            return String.valueOf(rows.size());
        } catch (Exception e) {
            return e.getTypeName() + ' ' + e.getMessage();
        }
    }
    @IsTest static void combinations() {
        String contact = String.valueOf(Crypto.getRandomLong()) + '@example.invalid';
        User reader = new User(ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id,
            Username=contact, Email=contact, LastName='Boundary', Alias='boundary',
            TimeZoneSidKey='America/Los_Angeles', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
        Database.insert(reader, AccessLevel.SYSTEM_MODE);
        System.runAs(reader) {
            List<Account> accounts = new List<Account>();
            for (Integer i=0; i<203; i++) accounts.add(new Account(Name='Predicate '+i));
            Database.insert(accounts, AccessLevel.SYSTEM_MODE);
            List<Id> ids = new List<Id>();
            for (Account a: accounts) ids.add(a.Id);
            List<Id> small = new List<Id>{ids.remove(202),ids.remove(201)};
            List<String> results = new List<String>();
            for (String filter: new List<String>{
                'RecordId IN :ids AND RecordId = :one',
                'RecordId IN :ids AND RecordId IN :small',
                'RecordId IN :ids AND RecordId IN :ids',
                'RecordId IN :ids AND RecordId IN :ids AND RecordId = :one',
                'RecordId IN :ids AND RecordId = :one AND RecordId IN :small',
                '(RecordId IN :ids OR RecordId = :one)',
                'RecordId IN :ids AND HasReadAccess=true',
                'RecordId IN :small AND RecordId = :one'
            }) results.add(query(filter, ids, small));
            Id actor = UserInfo.getUserId(), one = ids[0];
            try {
                List<UserRecordAccess> matches = [SELECT RecordId,HasEditAccess FROM UserRecordAccess
                    WHERE UserId=:actor AND RecordId IN :ids AND RecordId=:one];
                results.add('listFirst='+matches.size());
            } catch (Exception e) { results.add('listFirst='+e.getMessage()); }
            try {
                List<UserRecordAccess> matches = [SELECT RecordId,HasEditAccess FROM UserRecordAccess
                    WHERE UserId=:actor AND RecordId=:one AND RecordId IN :ids];
                results.add('listLast='+matches.size());
            } catch (Exception e) { results.add('listLast='+e.getMessage()); }
            System.assert(false, 'overflow '+String.join(results,'/'));
        }
    }
}
