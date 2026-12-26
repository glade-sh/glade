class Caller { }
class Asks {
    Set<Object> give() { return new Set<Caller>(); }
    String go() { return give() == null ? 'none' : 'taken'; }
}
System.debug('got ' + new Asks().go());
