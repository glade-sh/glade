interface Face { }
class Leaf implements Face { }
class Asks {
    String take(Set<Face> values) { return 'collection'; }
    String take(Object values) { return 'object'; }
    String go() { return take(new Set<Leaf>()); }
}
System.debug('got ' + new Asks().go());
