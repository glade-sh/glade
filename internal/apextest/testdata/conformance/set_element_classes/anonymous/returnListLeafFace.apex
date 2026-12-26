interface Face { }
class Leaf implements Face { }
class Asks {
    List<Face> give() { return new List<Leaf>(); }
    String go() { return give() == null ? 'none' : 'taken'; }
}
System.debug('got ' + new Asks().go());
