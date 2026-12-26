class Caller { }
class Asks {
    Map<String, Object> give() { return new Map<String, Caller>(); }
    String go() { return give() == null ? 'none' : 'taken'; }
}
System.debug('got ' + new Asks().go());
