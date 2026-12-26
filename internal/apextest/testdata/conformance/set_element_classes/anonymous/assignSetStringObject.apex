class Asks {
    String go() {
        Set<String> given = new Set<String>();
        Set<Object> kept = given;
        return 'taken';
    }
}
System.debug('got ' + new Asks().go());
