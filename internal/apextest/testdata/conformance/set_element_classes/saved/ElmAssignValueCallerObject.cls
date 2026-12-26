public class ElmAssignValueCallerObject {
    public class Caller { }
    public String go() {
        Map<String, Caller> given = new Map<String, Caller>();
        Map<String, Object> kept = given;
        return 'taken';
    }
}
