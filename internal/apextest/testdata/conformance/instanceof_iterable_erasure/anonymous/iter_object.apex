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
System.debug('P|iter|object'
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
