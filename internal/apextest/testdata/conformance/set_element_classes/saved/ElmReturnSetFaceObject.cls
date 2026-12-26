public class ElmReturnSetFaceObject {
    public interface Face { }
    public class Leaf implements Face { }
    public Set<Object> give() { return new Set<Face>(); }
    public String go() { return give() == null ? 'none' : 'taken'; }
}
