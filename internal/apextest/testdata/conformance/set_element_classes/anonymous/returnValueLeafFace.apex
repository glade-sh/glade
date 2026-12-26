interface Face { }
class Leaf implements Face { }
class Asks {
    Map<String, Face> give() { return new Map<String, Leaf>(); }
    String go() { return give() == null ? 'none' : 'taken'; }
}
System.debug('got ' + new Asks().go());
