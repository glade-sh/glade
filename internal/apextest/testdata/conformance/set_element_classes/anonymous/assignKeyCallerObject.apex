class Caller { }
class Asks {
    String go() {
        Map<Caller, String> given = new Map<Caller, String>();
        Map<Object, String> kept = given;
        return 'taken';
    }
}
System.debug('got ' + new Asks().go());
