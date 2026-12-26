interface Face { }
class Leaf implements Face { }
class Asks {
    String take(Set<Object> values) { return 'taken'; }
    String go() { return take(new Set<Face>()); }
}
System.debug('got ' + new Asks().go());
