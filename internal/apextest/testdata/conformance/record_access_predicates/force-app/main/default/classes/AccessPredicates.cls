@IsTest private class AccessPredicates {
    static String query(String filter, List<Id> ids, List<Id> small) {
        Id actor = UserInfo.getUserId(), one = ids[0], other = ids[1];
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
            for (Integer i=0; i<201; i++) accounts.add(new Account(Name='Predicate '+i));
            Database.insert(accounts, AccessLevel.SYSTEM_MODE);
            List<Id> ids = new List<Id>();
            for (Account a: accounts) ids.add(a.Id);
            List<Id> small = new List<Id>{ids[0],ids[1]};
            List<String> observations = new List<String>();
            for (Integer size: new List<Integer>{201,200,199,2}) {
                while (ids.size() > size) ids.remove(ids.size()-1);
                List<String> results = new List<String>();
                for (String filter: new List<String>{
                    'RecordId IN :ids',
                    'RecordId = :one AND RecordId IN :ids',
                    'RecordId IN :ids AND RecordId = :one',
                    '(RecordId IN :small AND RecordId IN :ids)',
                    'RecordId IN :ids AND RecordId IN :small',
                    '(RecordId = :one OR RecordId IN :ids)',
                    'RecordId = :one AND RecordId = :other',
                    'HasReadAccess = true AND RecordId IN :ids'
                }) results.add(query(filter, ids, small));
                observations.add(size+'='+String.join(results,'/'));
            }
            System.assert(false, 'sizes '+String.join(observations,';'));
        }
    }
}
