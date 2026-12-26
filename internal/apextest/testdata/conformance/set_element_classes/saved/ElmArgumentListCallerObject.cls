public class ElmArgumentListCallerObject {
    public class Caller { }
    public String take(List<Object> values) { return 'taken'; }
    public String go() { return take(new List<Caller>()); }
}
