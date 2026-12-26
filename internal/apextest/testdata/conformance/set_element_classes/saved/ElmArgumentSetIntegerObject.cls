public class ElmArgumentSetIntegerObject {
    public String take(Set<Object> values) { return 'taken'; }
    public String go() { return take(new Set<Integer>()); }
}
