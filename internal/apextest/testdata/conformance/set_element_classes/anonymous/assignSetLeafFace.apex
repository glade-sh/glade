interface Face { }
class Leaf implements Face { }
class Asks {
    String go() {
        Set<Leaf> given = new Set<Leaf>();
        Set<Face> kept = given;
        return 'taken';
    }
}
System.debug('got ' + new Asks().go());
