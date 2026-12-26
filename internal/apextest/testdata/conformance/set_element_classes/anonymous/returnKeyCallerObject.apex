class Caller { }
class Asks {
    Map<Object, String> give() { return new Map<Caller, String>(); }
    String go() { return give() == null ? 'none' : 'taken'; }
}
System.debug('got ' + new Asks().go());
