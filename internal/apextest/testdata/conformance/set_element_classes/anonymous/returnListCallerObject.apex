class Caller { }
class Asks {
    List<Object> give() { return new List<Caller>(); }
    String go() { return give() == null ? 'none' : 'taken'; }
}
System.debug('got ' + new Asks().go());
