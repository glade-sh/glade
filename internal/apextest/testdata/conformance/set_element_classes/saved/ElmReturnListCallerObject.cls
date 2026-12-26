public class ElmReturnListCallerObject {
    public class Caller { }
    public List<Object> give() { return new List<Caller>(); }
    public String go() { return give() == null ? 'none' : 'taken'; }
}
