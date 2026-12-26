public class ElmReturnListLeafFace {
    public interface Face { }
    public class Leaf implements Face { }
    public List<Face> give() { return new List<Leaf>(); }
    public String go() { return give() == null ? 'none' : 'taken'; }
}
