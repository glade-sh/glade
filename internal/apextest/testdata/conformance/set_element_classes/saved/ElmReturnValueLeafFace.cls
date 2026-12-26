public class ElmReturnValueLeafFace {
    public interface Face { }
    public class Leaf implements Face { }
    public Map<String, Face> give() { return new Map<String, Leaf>(); }
    public String go() { return give() == null ? 'none' : 'taken'; }
}
