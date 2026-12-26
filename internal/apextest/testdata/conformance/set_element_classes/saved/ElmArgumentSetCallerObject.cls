public class ElmArgumentSetCallerObject {
    public class Caller { }
    public String take(Set<Object> values) { return 'taken'; }
    public String go() { return take(new Set<Caller>()); }
}
