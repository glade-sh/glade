class Asks {
    String take(Set<Object> values) { return 'taken'; }
    String go() { return take(new Set<Account>()); }
}
System.debug('got ' + new Asks().go());
