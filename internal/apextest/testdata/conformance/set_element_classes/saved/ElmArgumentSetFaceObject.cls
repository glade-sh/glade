public class ElmArgumentSetFaceObject {
    public interface Face { }
    public class Leaf implements Face { }
    public String take(Set<Object> values) { return 'taken'; }
    public String go() { return take(new Set<Face>()); }
}
