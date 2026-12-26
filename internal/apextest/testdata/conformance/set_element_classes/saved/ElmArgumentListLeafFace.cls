public class ElmArgumentListLeafFace {
    public interface Face { }
    public class Leaf implements Face { }
    public String take(List<Face> values) { return 'taken'; }
    public String go() { return take(new List<Leaf>()); }
}
