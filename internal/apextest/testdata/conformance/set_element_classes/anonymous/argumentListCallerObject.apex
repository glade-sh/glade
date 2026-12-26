class Caller { }
class Asks {
    String take(List<Object> values) { return 'taken'; }
    String go() { return take(new List<Caller>()); }
}
System.debug('got ' + new Asks().go());
