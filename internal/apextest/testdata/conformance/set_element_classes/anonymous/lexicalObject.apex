class Caller {
    String pick(Set<Object> values) { return 'lexical'; }
    String read() { return pick(new Set<Object>()); }
}
System.assertEquals('lexical', new Caller().read());
System.debug('got ' + new Caller().read());
