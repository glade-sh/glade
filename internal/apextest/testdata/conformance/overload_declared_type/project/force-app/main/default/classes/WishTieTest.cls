@IsTest
private class WishTieTest {
    private static String recordsDeclaredAnswer() {
        List<SObject> s = new List<Account>{ new Account() };
        return WishTie.m(s);
    }
    @IsTest static void recordsDeclared() {
        String got;
        try { got = recordsDeclaredAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String accountsDeclaredAnswer() {
        List<Account> a = new List<Account>();
        return WishTie.m(a);
    }
    @IsTest static void accountsDeclared() {
        String got;
        try { got = accountsDeclaredAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String castOfNullAnswer() {
        Object o = null;
        return WishTie.m((List<SObject>) o);
    }
    @IsTest static void castOfNull() {
        String got;
        try { got = castOfNullAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String castOfAccountsAnswer() {
        Object o = new List<Account>();
        return WishTie.m((List<SObject>) o);
    }
    @IsTest static void castOfAccounts() {
        String got;
        try { got = castOfAccountsAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String inlineQueryAnswer() {
        return WishTie.m([SELECT Id FROM Account]);
    }
    @IsTest static void inlineQuery() {
        String got;
        try { got = inlineQueryAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String databaseQueryAnswer() {
        return WishTie.m(Database.query('SELECT Id FROM Account'));
    }
    @IsTest static void databaseQuery() {
        String got;
        try { got = databaseQueryAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String otherObjectAnswer() {
        return WishTie.m(new List<Contact>());
    }
    @IsTest static void otherObject() {
        String got;
        try { got = otherObjectAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String childRowsAnswer() {
        return WishTie.m(new Account().ChildAccounts);
    }
    @IsTest static void childRows() {
        String got;
        try { got = childRowsAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String recordsDeclaredReversedAnswer() {
        List<SObject> s = new List<Account>{ new Account() };
        return WishTieReversed.m(s);
    }
    @IsTest static void recordsDeclaredReversed() {
        String got;
        try { got = recordsDeclaredReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String accountsDeclaredReversedAnswer() {
        List<Account> a = new List<Account>();
        return WishTieReversed.m(a);
    }
    @IsTest static void accountsDeclaredReversed() {
        String got;
        try { got = accountsDeclaredReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String castOfNullReversedAnswer() {
        Object o = null;
        return WishTieReversed.m((List<SObject>) o);
    }
    @IsTest static void castOfNullReversed() {
        String got;
        try { got = castOfNullReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String castOfAccountsReversedAnswer() {
        Object o = new List<Account>();
        return WishTieReversed.m((List<SObject>) o);
    }
    @IsTest static void castOfAccountsReversed() {
        String got;
        try { got = castOfAccountsReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String inlineQueryReversedAnswer() {
        return WishTieReversed.m([SELECT Id FROM Account]);
    }
    @IsTest static void inlineQueryReversed() {
        String got;
        try { got = inlineQueryReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String databaseQueryReversedAnswer() {
        return WishTieReversed.m(Database.query('SELECT Id FROM Account'));
    }
    @IsTest static void databaseQueryReversed() {
        String got;
        try { got = databaseQueryReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String otherObjectReversedAnswer() {
        return WishTieReversed.m(new List<Contact>());
    }
    @IsTest static void otherObjectReversed() {
        String got;
        try { got = otherObjectReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String childRowsReversedAnswer() {
        return WishTieReversed.m(new Account().ChildAccounts);
    }
    @IsTest static void childRowsReversed() {
        String got;
        try { got = childRowsReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
