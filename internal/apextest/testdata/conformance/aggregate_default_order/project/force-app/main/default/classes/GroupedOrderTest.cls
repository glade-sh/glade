@IsTest
private class GroupedOrderTest {
    @TestSetup
    static void createOwners() {
        List<User> users = new List<User>();
        for (Integer i = 0; i < 3; i++) {
            String address = 'group-order-' + UserInfo.getOrganizationId() + '-' + i + '@example.invalid';
            users.add(new User(LastName = 'GroupedOrder' + i, Alias = 'grp' + i,
                Email = address, Username = address, ProfileId = UserInfo.getProfileId(),
                TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8',
                LanguageLocaleKey = 'en_US'));
        }
        insert users;
    }

    @IsTest static void forwardOrder() { observe(false, 0); }
    @IsTest static void reverseOrder() { observe(true, 0); }

    @IsTest static void rejectForward1() { observe(false, 1); }
    @IsTest static void rejectForward2() { observe(false, 2); }
    @IsTest static void rejectForward3() { observe(false, 3); }
    @IsTest static void rejectReverse1() { observe(true, 1); }
    @IsTest static void rejectReverse2() { observe(true, 2); }
    @IsTest static void rejectReverse3() { observe(true, 3); }

    private static void observe(Boolean backwards, Integer rejection) {
        List<User> owners = [SELECT Id, LastName FROM User WHERE LastName LIKE 'GroupedOrder%' ORDER BY LastName];
        System.assertEquals(3, owners.size());
        Map<Id, String> labels = new Map<Id, String>();
        for (Integer i = 0; i < owners.size(); i++) {
            labels.put(owners[i].Id, 'owner' + i);
        }
        List<String> industries = new List<String>{'Energy', null, 'Banking', 'Energy',
            'Technology', 'Banking', 'Education', null, 'Energy', 'Technology', 'Energy'};
        List<Integer> numbers = new List<Integer>{12, 3, 100, 7, 3};
        List<Account> accounts = new List<Account>();
        List<Integer> keys = new List<Integer>();
        Map<Integer, Id> accountIds = new Map<Integer, Id>();
        for (Integer n = 0; n < 27; n++) {
            Integer i = Math.mod((backwards ? 26 - n : n) * 11 + 5, 27);
            keys.add(i);
            accounts.add(new Account(Name = 'Firm' + i, Industry = industries[Math.mod(i, 11)],
                NumberOfEmployees = numbers[Math.mod(i, 5)], OwnerId = owners[Math.mod(i, 3)].Id));
        }
        insert accounts;
        for (Integer n = 0; n < accounts.size(); n++) {
            Integer i = keys[n];
            accountIds.put(i, accounts[n].Id);
            labels.put(accounts[n].Id, 'firm' + i);
            Test.setCreatedDate(accounts[n].Id, Datetime.newInstanceGMT(2015 + Math.mod(i * 3, 7), 7, 10, 12, 0, 0));
        }
        List<Contact> contacts = new List<Contact>();
        for (Integer i : keys) {
            contacts.add(new Contact(LastName = 'Person' + i,
                AccountId = accountIds.get(Math.mod(i * 3, 8)),
                Birthdate = Date.newInstance(1990, 6, 1 + Math.mod(i * 3, 7)),
                HasOptedOutOfEmail = Math.mod(i, 3) == 0));
        }
        insert contacts;
        if (rejection > 0) {
            observeRejection(rejection);
            return;
        }
        for (Integer repeat = 1; repeat <= 3; repeat++) {
            emit('industry', repeat, labels,
                'SELECT Industry, COUNT(Id) FROM Account GROUP BY Industry', 'Industry expr0');
            emit('date', repeat, labels,
                'SELECT Birthdate, COUNT(Id) FROM Contact GROUP BY Birthdate', 'Birthdate expr0');
            emit('checkbox', repeat, labels,
                'SELECT HasOptedOutOfEmail, COUNT(Id) FROM Contact GROUP BY HasOptedOutOfEmail', 'HasOptedOutOfEmail expr0');
            emit('owner', repeat, labels,
                'SELECT OwnerId, COUNT(Id) FROM Account GROUP BY OwnerId', 'OwnerId expr0');
            emit('number', repeat, labels,
                'SELECT NumberOfEmployees, COUNT(Id) FROM Account GROUP BY NumberOfEmployees', 'NumberOfEmployees expr0');
            emit('year', repeat, labels,
                'SELECT CALENDAR_YEAR(CreatedDate) yr, COUNT(Id) FROM Account GROUP BY CALENDAR_YEAR(CreatedDate)', 'yr expr0');
            emit('pairs', repeat, labels,
                'SELECT Industry, NumberOfEmployees, COUNT(Id) FROM Account GROUP BY Industry, NumberOfEmployees', 'Industry NumberOfEmployees expr0');
            emit('having', repeat, labels,
                'SELECT Industry, COUNT(Id) FROM Account GROUP BY Industry HAVING COUNT(Id) > 4', 'Industry expr0');
            emit('where', repeat, labels,
                'SELECT Industry, COUNT(Id) FROM Account WHERE NumberOfEmployees > 5 GROUP BY Industry', 'Industry expr0');
            emit('limited', repeat, labels,
                'SELECT Industry, COUNT(Id) FROM Account GROUP BY Industry LIMIT 3', 'Industry expr0');
            emit('rollup', repeat, labels,
                'SELECT Industry, NumberOfEmployees, GROUPING(Industry) gi, GROUPING(NumberOfEmployees) gn, COUNT(Id) FROM Account GROUP BY ROLLUP(Industry, NumberOfEmployees)', 'Industry NumberOfEmployees gi gn expr0');
            emit('cube', repeat, labels,
                'SELECT Industry, NumberOfEmployees, GROUPING(Industry) gi, GROUPING(NumberOfEmployees) gn, COUNT(Id) FROM Account GROUP BY CUBE(Industry, NumberOfEmployees)', 'Industry NumberOfEmployees gi gn expr0');
            emit('global', repeat, labels,
                'SELECT COUNT(Id), MAX(NumberOfEmployees) peak FROM Account', 'expr0 peak');
            emit('distinct', repeat, labels,
                'SELECT COUNT_DISTINCT(Industry) FROM Account', 'expr0');
            emit('groupedDistinct', repeat, labels,
                'SELECT Industry, COUNT_DISTINCT(NumberOfEmployees) FROM Account GROUP BY Industry', 'Industry expr0');
            emit('parent', repeat, labels,
                'SELECT Account.Industry ind, COUNT(Id) FROM Contact GROUP BY Account.Industry', 'ind expr0');
            emit('child', repeat, labels,
                'SELECT AccountId, COUNT(Id) FROM Contact GROUP BY AccountId', 'AccountId expr0');
            emit('ordered', repeat, labels,
                'SELECT NumberOfEmployees, COUNT(Id) FROM Account GROUP BY NumberOfEmployees ORDER BY NumberOfEmployees DESC', 'NumberOfEmployees expr0');
            emit('empty', repeat, labels,
                'SELECT Industry, COUNT(Id) FROM Account WHERE NumberOfEmployees < 0 GROUP BY Industry', 'Industry expr0');
        }
    }

    private static void observeRejection(Integer repeat) {
        try {
            queryUngroupableDescription();
        } catch (QueryException e) {
            System.debug('GROUP|rejected|' + repeat + '|' + e.getTypeName() + ': ' + e.getMessage());
            return;
        }
        System.assert(false, 'Expected Database.query to reject GROUP BY Description');
    }

    private static void queryUngroupableDescription() {
        // Preserve the native for-loop query route. The replay checks this frame for an uncaught failure.
        for (AggregateResult row : Database.query(
            'SELECT Description, COUNT(Id) FROM Account GROUP BY Description')) {
            break;
        }
    }

    private static void emit(String shape, Integer repeat, Map<Id, String> labels,
                             String query, String fields) {
        List<String> rows = new List<String>();
        try {
            for (AggregateResult row : Database.query(query)) {
                List<String> cells = new List<String>();
                for (String field : fields.split(' ')) {
                    Object value = row.get(field);
                    if (field == 'OwnerId' || field == 'AccountId') {
                        String label = labels.get((Id)value);
                        System.assertNotEquals(null, label);
                        cells.add(label);
                    } else if (field == 'Birthdate') {
                        Date day = (Date)value;
                        cells.add(day.year() + '-' + day.month() + '-' + day.day());
                    } else {
                        cells.add(value == null ? 'null' : String.valueOf(value));
                    }
                }
                rows.add(String.join(cells, '/'));
            }
        } catch (QueryException e) {
            rows.add(e.getTypeName() + ': ' + e.getMessage());
        }
        System.debug('GROUP|' + shape + '|' + repeat + '|' + String.join(rows, ','));
    }
}
