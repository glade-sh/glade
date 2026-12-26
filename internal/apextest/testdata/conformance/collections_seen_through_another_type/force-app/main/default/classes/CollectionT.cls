@IsTest
private class CollectionT {
    @IsTest
    static void mapPutContact() {
        String rows = 'ROWS';
        Map<String, Account> narrow = new Map<String, Account>();
        Object held = narrow;
        Map<String, Object> wide = (Map<String, Object>) held;
        try {
            wide.put('a', new Contact(LastName = 'c'));
            rows += '\nput of a Contact: done';
        } catch (Exception e) {
            rows += '\nput of a Contact: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nafterwards: narrow ' + narrow.size() + ' ' + narrow.keySet() + ', wide ' + wide.size();
        try {
            Account a = narrow.get('a');
            rows += '\nread: ' + (a == null ? 'null' : 'a record');
            rows += '\nread through narrow: done';
        } catch (Exception e) {
            rows += '\nread through narrow: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void mapPutText() {
        String rows = 'ROWS';
        Map<String, Account> narrow = new Map<String, Account>();
        Object held = narrow;
        Map<String, Object> wide = (Map<String, Object>) held;
        try {
            wide.put('b', 'text');
            rows += '\nput of a text: done';
        } catch (Exception e) {
            rows += '\nput of a text: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nafterwards: narrow ' + narrow.size() + ' ' + narrow.keySet() + ', wide ' + wide.size();
        try {
            Account a = narrow.get('b');
            rows += '\nread: ' + (a == null ? 'null' : 'a record');
            rows += '\nread through narrow: done';
        } catch (Exception e) {
            rows += '\nread through narrow: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void mapPutAll() {
        String rows = 'ROWS';
        Map<String, Account> narrow = new Map<String, Account>();
        Object held = narrow;
        Map<String, Object> wide = (Map<String, Object>) held;
        try {
            wide.putAll(new Map<String, Object>{ 'a' => new Contact(LastName = 'c') });
            rows += '\nputAll of a Map<String, Object> with a Contact: done';
        } catch (Exception e) {
            rows += '\nputAll of a Map<String, Object> with a Contact: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nafterwards: narrow ' + narrow.size() + ' ' + narrow.keySet() + ', wide ' + wide.size();
        try {
            Account a = narrow.get('a');
            rows += '\nread: ' + (a == null ? 'null' : 'a record');
            rows += '\nread through narrow: done';
        } catch (Exception e) {
            rows += '\nread through narrow: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void listAddContact() {
        String rows = 'ROWS';
        List<Account> narrow = new List<Account>();
        Object held = narrow;
        List<Object> wide = (List<Object>) held;
        try {
            wide.add(new Contact(LastName = 'c'));
            rows += '\nadd of a Contact: done';
        } catch (Exception e) {
            rows += '\nadd of a Contact: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nafterwards: narrow ' + narrow.size() + ', wide ' + wide.size();
        try {
            Account a = narrow[0];
            rows += '\nread: ' + (a == null ? 'null' : 'a record');
            rows += '\nread through narrow: done';
        } catch (Exception e) {
            rows += '\nread through narrow: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void listAddText() {
        String rows = 'ROWS';
        List<Account> narrow = new List<Account>();
        Object held = narrow;
        List<Object> wide = (List<Object>) held;
        try {
            wide.add('text');
            rows += '\nadd of a text: done';
        } catch (Exception e) {
            rows += '\nadd of a text: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        rows += '\nafterwards: narrow ' + narrow.size() + ', wide ' + wide.size();
        try {
            Account a = narrow[0];
            rows += '\nread: ' + (a == null ? 'null' : 'a record');
            rows += '\nread through narrow: done';
        } catch (Exception e) {
            rows += '\nread through narrow: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void madeEmpty() {
        String rows = 'ROWS';
        Object fresh = Type.forName('Map<Id, Contract>').newInstance();
        Map<Id, SObject> made;
        try {
            made = (Map<Id, SObject>) fresh;
            rows += '\ncast to Map<Id, SObject>: done';
        } catch (Exception e) {
            rows += '\ncast to Map<Id, SObject>: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            Map<Id, Contact> other = (Map<Id, Contact>) made;
            rows += '\ncast to Map<Id, Contact>: done';
        } catch (Exception e) {
            rows += '\ncast to Map<Id, Contact>: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            Map<Id, Contract> back = (Map<Id, Contract>) made;
            rows += '\ncast to Map<Id, Contract>: done';
        } catch (Exception e) {
            rows += '\ncast to Map<Id, Contract>: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void madeFilled() {
        String rows = 'ROWS';
        Object fresh = Type.forName('Map<Id, Contract>').newInstance();
        Map<Id, SObject> made;
        try {
            made = (Map<Id, SObject>) fresh;
            rows += '\ncast to Map<Id, SObject>: done';
        } catch (Exception e) {
            rows += '\ncast to Map<Id, SObject>: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            made.put(UserInfo.getUserId(), new Contract());
            rows += '\nput of a Contract: done';
        } catch (Exception e) {
            rows += '\nput of a Contract: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            Map<Id, Contact> other = (Map<Id, Contact>) made;
            rows += '\ncast to Map<Id, Contact>: done';
        } catch (Exception e) {
            rows += '\ncast to Map<Id, Contact>: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            Map<Id, Contract> back = (Map<Id, Contract>) made;
            rows += '\ncast to Map<Id, Contract>: done';
        } catch (Exception e) {
            rows += '\ncast to Map<Id, Contract>: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void madeWithBlankEmpty() {
        String rows = 'ROWS';
        Object fresh = Type.forName('Map<Id, Contract >').newInstance();
        Map<Id, SObject> made;
        try {
            made = (Map<Id, SObject>) fresh;
            rows += '\ncast to Map<Id, SObject>: done';
        } catch (Exception e) {
            rows += '\ncast to Map<Id, SObject>: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            Map<Id, Contact> other = (Map<Id, Contact>) made;
            rows += '\ncast to Map<Id, Contact>: done';
        } catch (Exception e) {
            rows += '\ncast to Map<Id, Contact>: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            Map<Id, Contract> back = (Map<Id, Contract>) made;
            rows += '\ncast to Map<Id, Contract>: done';
        } catch (Exception e) {
            rows += '\ncast to Map<Id, Contract>: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
    @IsTest
    static void madeWithBlankFilled() {
        String rows = 'ROWS';
        Object fresh = Type.forName('Map<Id, Contract >').newInstance();
        Map<Id, SObject> made;
        try {
            made = (Map<Id, SObject>) fresh;
            rows += '\ncast to Map<Id, SObject>: done';
        } catch (Exception e) {
            rows += '\ncast to Map<Id, SObject>: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            made.put(UserInfo.getUserId(), new Contract());
            rows += '\nput of a Contract: done';
        } catch (Exception e) {
            rows += '\nput of a Contract: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            Map<Id, Contact> other = (Map<Id, Contact>) made;
            rows += '\ncast to Map<Id, Contact>: done';
        } catch (Exception e) {
            rows += '\ncast to Map<Id, Contact>: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            Map<Id, Contract> back = (Map<Id, Contract>) made;
            rows += '\ncast to Map<Id, Contract>: done';
        } catch (Exception e) {
            rows += '\ncast to Map<Id, Contract>: ' + e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, rows);
    }
}
