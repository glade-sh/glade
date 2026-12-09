public without sharing class NbG3P31ScopeVERSIONWork {
    public static User otherOwner() {
        String nonce = String.valueOf(Crypto.getRandomInteger()).replace('-', '');
        User other = new User(Alias='nacreown', LastName='Nacre Other Owner', Email='nacre-owner@example.invalid',
            Username='nacre-owner.' + nonce + '@example.invalid', ProfileId=UserInfo.getProfileId(),
            TimeZoneSidKey='GMT', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
        insert other;
        return other;
    }

    public static void seedOwned(User other) {
        insert new List<Account>{new Account(Name='Nacre Orchard A'), new Account(Name='Nacre Orchard B'),
            new Account(Name='Nacre Orchard C', OwnerId=other.Id)};
    }

    public static List<String> names(Object value, String field) {
        List<String> names = new List<String>();
        for (SObject record : ((Database.CursorFetchResult)value).getRecords()) {
            names.add(String.valueOf(record.get(field)));
        }
        return names;
    }

    public static String offsets(Object value) {
        Database.PaginationCursor cursor = (Database.PaginationCursor)value;
        Integer size = cursor.getNumRecords();
        String first = size == 0 ? '[]' : JSON.serialize(names(cursor.fetchPage(0, 1), 'Name'));
        String second = size < 2 ? '[]' : JSON.serialize(names(cursor.fetchPage(1, 1), 'Name'));
        return 'count=' + size + ';first=' + first + ';offset=' + second;
    }
}
