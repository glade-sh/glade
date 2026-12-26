class Caller { }
class Asks {
    String take(Set<Object> values) { return 'collection'; }
    String take(Object values) { return 'object'; }
    String go() { return take(new Set<Caller>()); }
}
System.debug('got ' + new Asks().go());
