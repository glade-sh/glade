interface Face { }
class Leaf implements Face { }
class Asks {
    String take(Set<Face> values) { return 'taken'; }
    String go() { return take(new Set<Leaf>()); }
}
System.debug('got ' + new Asks().go());
