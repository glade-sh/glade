public class ElmReturnKeyCallerObject {
    public class Caller { }
    public Map<Object, String> give() { return new Map<Caller, String>(); }
    public String go() { return give() == null ? 'none' : 'taken'; }
}
