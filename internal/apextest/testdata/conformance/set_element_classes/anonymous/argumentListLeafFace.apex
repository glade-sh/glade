interface Face { }
class Leaf implements Face { }
class Asks {
    String take(List<Face> values) { return 'taken'; }
    String go() { return take(new List<Leaf>()); }
}
System.debug('got ' + new Asks().go());
