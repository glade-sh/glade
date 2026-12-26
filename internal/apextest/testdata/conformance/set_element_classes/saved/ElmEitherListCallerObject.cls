public class ElmEitherListCallerObject {
    public class Caller { }
    public String take(List<Object> values) { return 'collection'; }
    public String take(Object values) { return 'object'; }
    public String go() { return take(new List<Caller>()); }
}
