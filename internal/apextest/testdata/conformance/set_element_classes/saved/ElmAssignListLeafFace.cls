public class ElmAssignListLeafFace {
    public interface Face { }
    public class Leaf implements Face { }
    public String go() {
        List<Leaf> given = new List<Leaf>();
        List<Face> kept = given;
        return 'taken';
    }
}
