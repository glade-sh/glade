public class ElmAssignSetLeafFace {
    public interface Face { }
    public class Leaf implements Face { }
    public String go() {
        Set<Leaf> given = new Set<Leaf>();
        Set<Face> kept = given;
        return 'taken';
    }
}
