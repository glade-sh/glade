class Caller { }
class Asks {
    String take(Map<String, Object> values) { return 'collection'; }
    String take(Object values) { return 'object'; }
    String go() { return take(new Map<String, Caller>()); }
}
System.debug('got ' + new Asks().go());
