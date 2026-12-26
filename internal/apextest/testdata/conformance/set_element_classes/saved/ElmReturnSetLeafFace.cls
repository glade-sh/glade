public class ElmReturnSetLeafFace {
    public interface Face { }
    public class Leaf implements Face { }
    public Set<Face> give() { return new Set<Leaf>(); }
    public String go() { return give() == null ? 'none' : 'taken'; }
}
