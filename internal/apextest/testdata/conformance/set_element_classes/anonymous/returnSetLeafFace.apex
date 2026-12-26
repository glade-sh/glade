interface Face { }
class Leaf implements Face { }
class Asks {
    Set<Face> give() { return new Set<Leaf>(); }
    String go() { return give() == null ? 'none' : 'taken'; }
}
System.debug('got ' + new Asks().go());
