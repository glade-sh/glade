public class S060Prefix {
    public static Map<Id,String> labels = new Map<Id,String>();
    public static Id parent;
    public static Id boss;
    public static Map<String,String> results = new Map<String,String>();
    public static void seed(String stem, Boolean exact) {
        Account container = new Account(Name='S060Parent');
        insert container;
        parent = container.Id;
        Contact manager = new Contact(LastName='S060Manager');
        insert manager;
        boss = manager.Id;
        List<Account> accounts = new List<Account>();
        List<Contact> contacts = new List<Contact>();
        for (String digit : new List<String>{'4','0','2','2','8','6'}) {
            String n = exact ? stem : stem + 'S060' + digit;
            String label = 'r' + accounts.size();
            accounts.add(new Account(Name=n, Description=label, Phone='000' + digit, ParentId=parent));
            contacts.add(new Contact(LastName=n, Description=label, Phone='000' + digit, AccountId=parent, ReportsToId=boss));
        }
        insert accounts;
        insert contacts;
        for (Account a : accounts) labels.put(a.Id, a.Description);
        for (Contact c : contacts) labels.put(c.Id, c.Description);
    }
    public static String sequence(List<SObject> parents, String relation) {
        List<String> answer = new List<String>();
        for (SObject p : parents) {
            if (relation == '') {
                answer.add(labels.containsKey((Id)p.get('Id')) ? labels.get((Id)p.get('Id')) : 'outside');
            } else {
                List<SObject> children = p.getSObjects(relation);
                if (children != null) for (SObject c : children) answer.add(labels.get((Id)c.get('Id')));
            }
        }
        return String.join(answer, ',');
    }
    public static void observe(String key, String q, String relation, Boolean cursor) {
        try {
            List<SObject> rows = new List<SObject>();
            if (cursor) {
                Database.QueryLocatorIterator it = Database.getQueryLocator(q).iterator();
                while (it.hasNext()) rows.add(it.next());
            } else {
                rows = Database.query(q);
            }
            results.put(key, sequence(rows, relation));
        } catch (Exception e) {
            results.put(key, e.getTypeName() + ': ' + e.getMessage());
        }
    }
    public static void measure(String key, String clause, String relation, String window, String tail, Boolean cursor) {
        String field = relation == '' ? 'Name' : 'LastName';
        for (String order : new List<String>{'default', 'id', 'field'}) {
            String sortClause = order == 'id' ? ' ORDER BY Id' : (order == 'field' ? ' ORDER BY ' + field + (relation == '' ? '' : ' DESC') + ', Id' : '');
            String q = clause + sortClause + window;
            if (relation == 'Contacts') q = 'SELECT Id, (' + q + ') FROM Account WHERE Id = :parent';
            if (relation == 'DirectReports') q = 'SELECT Id, (' + q + ') FROM Contact WHERE Id = :boss';
            observe(key + '/' + order, q + tail, relation, cursor);
        }
    }
    public static void prior() {
        insert new List<Account>{new Account(Name='YXS0609',AccountNumber='S060prior',Description='S060prior9'),new Account(Name='YXS0601',AccountNumber='S060prior',Description='S060prior1')};
    }
    public static void measureScopeChild() {
        for (String order : new List<String>{'default','id','field'}) {
            String sortClause = order == 'default' ? '' : (order == 'id' ? ' ORDER BY Id' : ' ORDER BY LastName DESC, Id');
            observe('contacts/' + order, 'SELECT Id, (SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JX%\'' + sortClause + ') FROM Account USING SCOPE mine WHERE Id=:parent', 'Contacts', false);
        }
    }
    public static String inlineShape() {
        S060Prefix.seed('JX', false);
        Id parentId = S060Prefix.parent;
        S060Prefix.results.put('literal_account', S060Prefix.sequence([SELECT Id, Name FROM Account WHERE Name LIKE 'JX%'], ''));
        S060Prefix.results.put('literal_contacts', S060Prefix.sequence([SELECT Id,(SELECT Id, LastName FROM Contacts WHERE LastName LIKE 'JX%') FROM Account WHERE Id = :parentId], 'Contacts'));
        String pattern = 'JX%';
        S060Prefix.results.put('bound_account', S060Prefix.sequence([SELECT Id, Name FROM Account WHERE Name LIKE :pattern], ''));
        S060Prefix.results.put('bound_contacts', S060Prefix.sequence([SELECT Id,(SELECT Id, LastName FROM Contacts WHERE LastName LIKE :pattern) FROM Account WHERE Id = :parentId], 'Contacts'));
        S060Prefix.measure('control_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JX%\'', '', '', '', false);
        S060Prefix.measure('control_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JX%\'', 'Contacts', '', '', false);
        S060Prefix.measure('empty_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JY%\'', '', '', '', false);
        S060Prefix.measure('empty_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JY%\'', 'Contacts', '', '', false);
        return JSON.serialize(results);
    }
    public static String locatorShape() {
        S060Prefix.seed('JX', false);
        S060Prefix.measure('J%_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'J%\'', '', '', '', true);
        S060Prefix.measure('J%_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'J%\'', 'Contacts', '', '', true);
        S060Prefix.measure('JX%_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JX%\'', '', '', '', true);
        S060Prefix.measure('JX%_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JX%\'', 'Contacts', '', '', true);
        S060Prefix.measure('JY%_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JY%\'', '', '', '', true);
        S060Prefix.measure('JY%_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JY%\'', 'Contacts', '', '', true);
        return JSON.serialize(results);
    }
    public static String threshold() {
        S060Prefix.seed('JX', false);
        S060Prefix.measure('J%_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'J%\'', '', '', '', false);
        S060Prefix.measure('J%_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'J%\'', 'Contacts', '', '', false);
        S060Prefix.measure('JX%_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JX%\'', '', '', '', false);
        S060Prefix.measure('JX%_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JX%\'', 'Contacts', '', '', false);
        S060Prefix.measure('JXS%_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JXS%\'', '', '', '', false);
        S060Prefix.measure('JXS%_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JXS%\'', 'Contacts', '', '', false);
        S060Prefix.measure('JY%_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JY%\'', '', '', '', false);
        S060Prefix.measure('JY%_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JY%\'', 'Contacts', '', '', false);
        return JSON.serialize(results);
    }
    public static String escaped() {
        S060Prefix.seed('J%_\\', false);
        S060Prefix.measure('early_percent_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'J%S%\'', '', '', '', false);
        S060Prefix.measure('early_percent_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'J%S%\'', 'Contacts', '', '', false);
        S060Prefix.measure('early_under_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'J___S%\'', '', '', '', false);
        S060Prefix.measure('early_under_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'J___S%\'', 'Contacts', '', '', false);
        S060Prefix.measure('escaped_percent_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'J\\%%\'', '', '', '', false);
        S060Prefix.measure('escaped_percent_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'J\\%%\'', 'Contacts', '', '', false);
        S060Prefix.measure('escaped_under_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'J\\%\\_%\'', '', '', '', false);
        S060Prefix.measure('escaped_under_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'J\\%\\_%\'', 'Contacts', '', '', false);
        S060Prefix.measure('escaped_slash_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'J\\%\\_\\\\%\'', '', '', '', false);
        S060Prefix.measure('escaped_slash_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'J\\%\\_\\\\%\'', 'Contacts', '', '', false);
        S060Prefix.measure('absent_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JY%\'', '', '', '', false);
        S060Prefix.measure('absent_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JY%\'', 'Contacts', '', '', false);
        return JSON.serialize(results);
    }
    public static String unicodeBMP() {
        S060Prefix.seed('éé', false);
        S060Prefix.measure('prefix1_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'é%\'', '', '', '', false);
        S060Prefix.measure('prefix1_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'é%\'', 'Contacts', '', '', false);
        S060Prefix.measure('prefix2_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'éé%\'', '', '', '', false);
        S060Prefix.measure('prefix2_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'éé%\'', 'Contacts', '', '', false);
        S060Prefix.measure('prefix3_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'ééS%\'', '', '', '', false);
        S060Prefix.measure('prefix3_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'ééS%\'', 'Contacts', '', '', false);
        S060Prefix.measure('prefix4_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'éX%\'', '', '', '', false);
        S060Prefix.measure('prefix4_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'éX%\'', 'Contacts', '', '', false);
        return JSON.serialize(results);
    }
    public static String unicodeAstral() {
        S060Prefix.seed('😀é', false);
        S060Prefix.measure('prefix1_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'😀%\'', '', '', '', false);
        S060Prefix.measure('prefix1_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'😀%\'', 'Contacts', '', '', false);
        S060Prefix.measure('prefix2_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'😀é%\'', '', '', '', false);
        S060Prefix.measure('prefix2_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'😀é%\'', 'Contacts', '', '', false);
        S060Prefix.measure('prefix3_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'😀éS%\'', '', '', '', false);
        S060Prefix.measure('prefix3_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'😀éS%\'', 'Contacts', '', '', false);
        S060Prefix.measure('prefix4_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'😀X%\'', '', '', '', false);
        S060Prefix.measure('prefix4_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'😀X%\'', 'Contacts', '', '', false);
        return JSON.serialize(results);
    }
    public static String exactOne() {
        S060Prefix.seed('J', true);
        S060Prefix.measure('exact_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'J\'', '', '', '', false);
        S060Prefix.measure('exact_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'J\'', 'Contacts', '', '', false);
        S060Prefix.measure('wildcard_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'J%\'', '', '', '', false);
        S060Prefix.measure('wildcard_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'J%\'', 'Contacts', '', '', false);
        S060Prefix.measure('absent_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JY\'', '', '', '', false);
        S060Prefix.measure('absent_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JY\'', 'Contacts', '', '', false);
        return JSON.serialize(results);
    }
    public static String exactTwo() {
        S060Prefix.seed('JX', true);
        S060Prefix.measure('exact_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JX\'', '', '', '', false);
        S060Prefix.measure('exact_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JX\'', 'Contacts', '', '', false);
        S060Prefix.measure('wildcard_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JX%\'', '', '', '', false);
        S060Prefix.measure('wildcard_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JX%\'', 'Contacts', '', '', false);
        S060Prefix.measure('absent_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JY\'', '', '', '', false);
        S060Prefix.measure('absent_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JY\'', 'Contacts', '', '', false);
        return JSON.serialize(results);
    }
    public static String windows() {
        S060Prefix.seed('JX', false);
        S060Prefix.measure('one_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JX%\'', '', ' LIMIT 1', '', false);
        S060Prefix.measure('one_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JX%\'', 'Contacts', ' LIMIT 1', '', false);
        S060Prefix.measure('three_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JX%\'', '', ' LIMIT 3', '', false);
        S060Prefix.measure('three_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JX%\'', 'Contacts', ' LIMIT 3', '', false);
        S060Prefix.measure('middle_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JX%\'', '', ' LIMIT 3 OFFSET 2', '', false);
        S060Prefix.measure('middle_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JX%\'', 'Contacts', ' LIMIT 3 OFFSET 2', '', false);
        S060Prefix.measure('empty_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JX%\'', '', ' LIMIT 3 OFFSET 9', '', false);
        S060Prefix.measure('empty_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JX%\'', 'Contacts', ' LIMIT 3 OFFSET 9', '', false);
        return JSON.serialize(results);
    }
    public static String projection() {
        S060Prefix.seed('JX', false);
        S060Prefix.measure('id', 'SELECT Id FROM Account WHERE Name LIKE \'JX%\'', '', '', '', false);
        S060Prefix.measure('wide', 'SELECT Id, LastName, Phone FROM Contacts WHERE LastName LIKE \'JX%\'', 'Contacts', '', '', false);
        S060Prefix.measure('reports', 'SELECT Id, LastName FROM DirectReports WHERE LastName LIKE \'JX%\'', 'DirectReports', '', '', false);
        S060Prefix.measure('empty', 'SELECT Id FROM Account WHERE Name LIKE \'JY%\'', '', '', '', false);
        return JSON.serialize(results);
    }
    public static String withScope() {
        S060Prefix.seed('JX', false);
        S060Prefix.measure('account', 'SELECT Id, Name FROM Account USING SCOPE mine WHERE Name LIKE \'JX%\'', '', '', '', false);
        S060Prefix.measureScopeChild();
        S060Prefix.measure('empty', 'SELECT Id, Name FROM Account USING SCOPE mine WHERE Name LIKE \'JY%\'', '', '', '', false);
        return JSON.serialize(results);
    }
    public static String withSecure() {
        S060Prefix.seed('JX', false);
        S060Prefix.measure('account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JX%\' WITH SECURITY_ENFORCED', '', '', '', false);
        S060Prefix.measure('contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JX%\'', 'Contacts', '', ' WITH SECURITY_ENFORCED', false);
        S060Prefix.measure('empty', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JY%\' WITH SECURITY_ENFORCED', '', '', '', false);
        return JSON.serialize(results);
    }
    public static String withUser() {
        S060Prefix.seed('JX', false);
        S060Prefix.measure('account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JX%\' WITH USER_MODE', '', '', '', false);
        S060Prefix.measure('contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JX%\'', 'Contacts', '', ' WITH USER_MODE', false);
        S060Prefix.measure('empty', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JY%\' WITH USER_MODE', '', '', '', false);
        return JSON.serialize(results);
    }
    public static String withLock() {
        S060Prefix.seed('JX', false);
        S060Prefix.measure('account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JX%\'', '', '', ' FOR UPDATE', false);
        S060Prefix.measure('contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JX%\'', 'Contacts', '', ' FOR UPDATE', false);
        S060Prefix.measure('empty', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JY%\'', '', '', ' FOR UPDATE', false);
        return JSON.serialize(results);
    }
    public static String selectivity() {
        S060Prefix.seed('JX', false);
        S060Prefix.measure('before_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JX%\'', '', '', '', false);
        S060Prefix.measure('before_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JX%\'', 'Contacts', '', '', false);
        List<Account> padding = new List<Account>();
        List<Contact> people = new List<Contact>();
        for (Integer n=0;n<120;n++) { padding.add(new Account(Name='S060Other'+n)); people.add(new Contact(LastName='S060Other'+n, AccountId=S060Prefix.parent)); }
        insert padding; insert people;
        S060Prefix.measure('after_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JX%\'', '', '', '', false);
        S060Prefix.measure('after_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JX%\'', 'Contacts', '', '', false);
        S060Prefix.measure('empty_account', 'SELECT Id, Name FROM Account WHERE Name LIKE \'JY%\'', '', '', '', false);
        S060Prefix.measure('empty_contacts', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'JY%\'', 'Contacts', '', '', false);
        return JSON.serialize(results);
    }
    public static String crossTxn() {
        S060Prefix.seed('YX', false);
        for (Account prior : [SELECT Id, Description FROM Account WHERE AccountNumber = 'S060prior']) S060Prefix.labels.put(prior.Id, prior.Description);
        S060Prefix.measure('mixed', 'SELECT Id, Name FROM Account WHERE Name LIKE \'YX%\'', '', '', '', false);
        S060Prefix.measure('empty', 'SELECT Id, Name FROM Account WHERE Name LIKE \'YY%\'', '', '', '', false);
        return JSON.serialize(results);
    }
    public static String phone() {
        S060Prefix.seed('JX', false);
        S060Prefix.measure('all', 'SELECT Id,Phone FROM Account WHERE Name LIKE \'JXS%\'', '', ' LIMIT 200', '', false);
        S060Prefix.measure('middle', 'SELECT Id,Phone FROM Account WHERE Name LIKE \'JXS%\'', '', ' LIMIT 3 OFFSET 1', '', false);
        S060Prefix.measure('absent', 'SELECT Id,Phone FROM Account WHERE Name LIKE \'JY%\'', '', ' LIMIT 1', '', false);
        return JSON.serialize(results);
    }
    public static String parentField() {
        S060Prefix.seed('JX', false);
        S060Prefix.measure('all', 'SELECT Id, Parent.Name FROM Account WHERE Name LIKE \'JXS%\'', '', ' LIMIT 200', '', false);
        S060Prefix.measure('middle', 'SELECT Id, Parent.Name FROM Account WHERE Name LIKE \'JXS%\'', '', ' LIMIT 3 OFFSET 1', '', false);
        S060Prefix.measure('absent', 'SELECT Id, Parent.Name FROM Account WHERE Name LIKE \'JY%\'', '', ' LIMIT 1', '', false);
        return JSON.serialize(results);
    }
    public static String fieldSet() {
        S060Prefix.seed('JX', false);
        S060Prefix.measure('all', 'SELECT FIELDS(STANDARD) FROM Account WHERE Name LIKE \'JXS%\'', '', ' LIMIT 200', '', false);
        S060Prefix.measure('middle', 'SELECT FIELDS(STANDARD) FROM Account WHERE Name LIKE \'JXS%\'', '', ' LIMIT 3 OFFSET 1', '', false);
        S060Prefix.measure('absent', 'SELECT FIELDS(STANDARD) FROM Account WHERE Name LIKE \'JY%\'', '', ' LIMIT 1', '', false);
        return JSON.serialize(results);
    }
}
