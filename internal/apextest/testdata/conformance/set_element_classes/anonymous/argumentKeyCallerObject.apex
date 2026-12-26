class Caller { }
class Asks {
    String take(Map<Object, String> values) { return 'taken'; }
    String go() { return take(new Map<Caller, String>()); }
}
System.debug('got ' + new Asks().go());
