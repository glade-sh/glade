public class ElmEitherSetCallerObject {
    public class Caller { }
    public String take(Set<Object> values) { return 'collection'; }
    public String take(Object values) { return 'object'; }
    public String go() { return take(new Set<Caller>()); }
}
