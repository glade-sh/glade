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
System.debug('P|iter|string'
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
