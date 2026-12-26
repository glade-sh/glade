class Caller { }
class Asks {
    String take(List<Object> values) { return 'collection'; }
    String take(Object values) { return 'object'; }
    String go() { return take(new List<Caller>()); }
}
System.debug('got ' + new Asks().go());
