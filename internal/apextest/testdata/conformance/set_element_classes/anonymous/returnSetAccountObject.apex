class Asks {
    Set<Object> give() { return new Set<Account>(); }
    String go() { return give() == null ? 'none' : 'taken'; }
}
System.debug('got ' + new Asks().go());
