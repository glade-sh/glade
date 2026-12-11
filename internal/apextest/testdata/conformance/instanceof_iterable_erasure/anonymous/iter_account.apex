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
System.debug('P|iter|account'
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
