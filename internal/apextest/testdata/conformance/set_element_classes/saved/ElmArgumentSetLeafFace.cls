public class ElmArgumentSetLeafFace {
    public interface Face { }
    public class Leaf implements Face { }
    public String take(Set<Face> values) { return 'taken'; }
    public String go() { return take(new Set<Leaf>()); }
}
