public class ElmAssignListCallerObject {
    public class Caller { }
    public String go() {
        List<Caller> given = new List<Caller>();
        List<Object> kept = given;
        return 'taken';
    }
}
