public class ElmArgumentValueLeafFace {
    public interface Face { }
    public class Leaf implements Face { }
    public String take(Map<String, Face> values) { return 'taken'; }
    public String go() { return take(new Map<String, Leaf>()); }
}
