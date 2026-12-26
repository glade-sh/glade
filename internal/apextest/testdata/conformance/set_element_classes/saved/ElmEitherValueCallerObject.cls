public class ElmEitherValueCallerObject {
    public class Caller { }
    public String take(Map<String, Object> values) { return 'collection'; }
    public String take(Object values) { return 'object'; }
    public String go() { return take(new Map<String, Caller>()); }
}
