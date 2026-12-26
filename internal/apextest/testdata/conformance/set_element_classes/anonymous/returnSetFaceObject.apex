interface Face { }
class Leaf implements Face { }
class Asks {
    Set<Object> give() { return new Set<Face>(); }
    String go() { return give() == null ? 'none' : 'taken'; }
}
System.debug('got ' + new Asks().go());
