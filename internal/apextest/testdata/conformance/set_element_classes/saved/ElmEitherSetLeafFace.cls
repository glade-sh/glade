public class ElmEitherSetLeafFace {
    public interface Face { }
    public class Leaf implements Face { }
    public String take(Set<Face> values) { return 'collection'; }
    public String take(Object values) { return 'object'; }
    public String go() { return take(new Set<Leaf>()); }
}
