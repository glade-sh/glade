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
System.debug('P|iter|raw'
    + '|plain=' + (plain instanceof Iterable)
    + '|strings=' + (strings instanceof Iterable)
    + '|accounts=' + (accounts instanceof Iterable)
    + '|only=' + (only instanceof Iterable)
    + '|stringList=' + (stringList instanceof Iterable)
    + '|accountList=' + (accountList instanceof Iterable)
    + '|stringSet=' + (stringSet instanceof Iterable)
    + '|stringMap=' + (stringMap instanceof Iterable)
    + '|text=' + (text instanceof Iterable)
    + '|nothing=' + (nothing instanceof Iterable));
