interface Face { }
class Leaf implements Face { }
class Asks {
    String go() {
        Set<Face> given = new Set<Face>();
        Set<Object> kept = given;
        return 'taken';
    }
}
System.debug('got ' + new Asks().go());
