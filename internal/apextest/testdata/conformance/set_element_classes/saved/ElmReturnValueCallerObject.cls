public class ElmReturnValueCallerObject {
    public class Caller { }
    public Map<String, Object> give() { return new Map<String, Caller>(); }
    public String go() { return give() == null ? 'none' : 'taken'; }
}
