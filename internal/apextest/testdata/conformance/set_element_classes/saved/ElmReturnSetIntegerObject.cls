public class ElmReturnSetIntegerObject {
    public Set<Object> give() { return new Set<Integer>(); }
    public String go() { return give() == null ? 'none' : 'taken'; }
}
