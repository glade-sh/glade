interface Face { }
class Leaf implements Face { }
class Asks {
    String go() {
        List<Leaf> given = new List<Leaf>();
        List<Face> kept = given;
        return 'taken';
    }
}
System.debug('got ' + new Asks().go());
