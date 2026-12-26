class Asks {
    Set<Object> give() { return new Set<Integer>(); }
    String go() { return give() == null ? 'none' : 'taken'; }
}
System.debug('got ' + new Asks().go());
