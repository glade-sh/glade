interface Face { }
class Leaf implements Face { }
class Asks {
    String go() {
        Map<String, Leaf> given = new Map<String, Leaf>();
        Map<String, Face> kept = given;
        return 'taken';
    }
}
System.debug('got ' + new Asks().go());
