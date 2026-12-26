interface Face { }
class Leaf implements Face { }
class Asks {
    String take(Map<String, Face> values) { return 'taken'; }
    String go() { return take(new Map<String, Leaf>()); }
}
System.debug('got ' + new Asks().go());
