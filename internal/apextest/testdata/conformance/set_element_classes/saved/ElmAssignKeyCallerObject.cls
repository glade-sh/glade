public class ElmAssignKeyCallerObject {
    public class Caller { }
    public String go() {
        Map<Caller, String> given = new Map<Caller, String>();
        Map<Object, String> kept = given;
        return 'taken';
    }
}
