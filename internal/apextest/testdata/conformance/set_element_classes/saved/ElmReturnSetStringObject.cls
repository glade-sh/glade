public class ElmReturnSetStringObject {
    public Set<Object> give() { return new Set<String>(); }
    public String go() { return give() == null ? 'none' : 'taken'; }
}
