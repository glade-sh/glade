public class ElmReturnSetAccountObject {
    public Set<Object> give() { return new Set<Account>(); }
    public String go() { return give() == null ? 'none' : 'taken'; }
}
