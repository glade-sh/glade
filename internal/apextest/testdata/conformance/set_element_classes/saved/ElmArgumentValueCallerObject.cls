public class ElmArgumentValueCallerObject {
    public class Caller { }
    public String take(Map<String, Object> values) { return 'taken'; }
    public String go() { return take(new Map<String, Caller>()); }
}
