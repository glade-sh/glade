class Caller { }
class Asks {
    String go() {
        List<Caller> given = new List<Caller>();
        List<Object> kept = given;
        return 'taken';
    }
}
System.debug('got ' + new Asks().go());
