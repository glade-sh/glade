public class ElmAssignSetCallerObject {
    public class Caller { }
    public String go() {
        Set<Caller> given = new Set<Caller>();
        Set<Object> kept = given;
        return 'taken';
    }
}
