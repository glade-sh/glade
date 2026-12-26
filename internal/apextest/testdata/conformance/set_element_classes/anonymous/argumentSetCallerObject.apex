class Caller { }
class Asks {
    String take(Set<Object> values) { return 'taken'; }
    String go() { return take(new Set<Caller>()); }
}
System.debug('got ' + new Asks().go());
