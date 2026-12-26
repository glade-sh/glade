public class ElmArgumentKeyCallerObject {
    public class Caller { }
    public String take(Map<Object, String> values) { return 'taken'; }
    public String go() { return take(new Map<Caller, String>()); }
}
