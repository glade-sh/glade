class Caller { }
class Asks {
    String go() {
        Set<Caller> given = new Set<Caller>();
        Set<Object> kept = given;
        return 'taken';
    }
}
System.debug('got ' + new Asks().go());
