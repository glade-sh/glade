public class ElmReturnSetCallerObject {
    public class Caller { }
    public Set<Object> give() { return new Set<Caller>(); }
    public String go() { return give() == null ? 'none' : 'taken'; }
}
