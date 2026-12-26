class Caller { }
class Asks {
    String go() {
        Map<String, Caller> given = new Map<String, Caller>();
        Map<String, Object> kept = given;
        return 'taken';
    }
}
System.debug('got ' + new Asks().go());
