@IsTest
private class IterProbeTest {
    @IsTest
    static void stringForm() {
        Object plain = new IterPlain();
        Object strings = new IterStrings();
        Object accounts = new IterAccounts();
        Object only = new IterOnly();
        Object stringList = new List<String>{'a'};
        Object accountList = new List<Account>();
        Object stringSet = new Set<String>{'a'};
        Object stringMap = new Map<String, String>{'a' => 'b'};
        Object text = 'a';
        Object nothing = null;
        System.assert(false, 'P|iter|string'
    + '|plain=' + (plain instanceof Iterable<String>)
    + '|strings=' + (strings instanceof Iterable<String>)
    + '|accounts=' + (accounts instanceof Iterable<String>)
    + '|only=' + (only instanceof Iterable<String>)
    + '|stringList=' + (stringList instanceof Iterable<String>)
    + '|accountList=' + (accountList instanceof Iterable<String>)
    + '|stringSet=' + (stringSet instanceof Iterable<String>)
    + '|stringMap=' + (stringMap instanceof Iterable<String>)
    + '|text=' + (text instanceof Iterable<String>)
    + '|nothing=' + (nothing instanceof Iterable<String>));
    }
    @IsTest
    static void accountForm() {
        Object plain = new IterPlain();
        Object strings = new IterStrings();
        Object accounts = new IterAccounts();
        Object only = new IterOnly();
        Object stringList = new List<String>{'a'};
        Object accountList = new List<Account>();
        Object stringSet = new Set<String>{'a'};
        Object stringMap = new Map<String, String>{'a' => 'b'};
        Object text = 'a';
        Object nothing = null;
        System.assert(false, 'P|iter|account'
    + '|plain=' + (plain instanceof Iterable<Account>)
    + '|strings=' + (strings instanceof Iterable<Account>)
    + '|accounts=' + (accounts instanceof Iterable<Account>)
    + '|only=' + (only instanceof Iterable<Account>)
    + '|stringList=' + (stringList instanceof Iterable<Account>)
    + '|accountList=' + (accountList instanceof Iterable<Account>)
    + '|stringSet=' + (stringSet instanceof Iterable<Account>)
    + '|stringMap=' + (stringMap instanceof Iterable<Account>)
    + '|text=' + (text instanceof Iterable<Account>)
    + '|nothing=' + (nothing instanceof Iterable<Account>));
    }
    @IsTest
    static void objectForm() {
        Object plain = new IterPlain();
        Object strings = new IterStrings();
        Object accounts = new IterAccounts();
        Object only = new IterOnly();
        Object stringList = new List<String>{'a'};
        Object accountList = new List<Account>();
        Object stringSet = new Set<String>{'a'};
        Object stringMap = new Map<String, String>{'a' => 'b'};
        Object text = 'a';
        Object nothing = null;
        System.assert(false, 'P|iter|object'
    + '|plain=' + (plain instanceof Iterable<Object>)
    + '|strings=' + (strings instanceof Iterable<Object>)
    + '|accounts=' + (accounts instanceof Iterable<Object>)
    + '|only=' + (only instanceof Iterable<Object>)
    + '|stringList=' + (stringList instanceof Iterable<Object>)
    + '|accountList=' + (accountList instanceof Iterable<Object>)
    + '|stringSet=' + (stringSet instanceof Iterable<Object>)
    + '|stringMap=' + (stringMap instanceof Iterable<Object>)
    + '|text=' + (text instanceof Iterable<Object>)
    + '|nothing=' + (nothing instanceof Iterable<Object>));
    }
}
