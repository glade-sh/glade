public class ElmArgumentSetAccountObject {
    public String take(Set<Object> values) { return 'taken'; }
    public String go() { return take(new Set<Account>()); }
}
