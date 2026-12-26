public class ElmAssignValueLeafFace {
    public interface Face { }
    public class Leaf implements Face { }
    public String go() {
        Map<String, Leaf> given = new Map<String, Leaf>();
        Map<String, Face> kept = given;
        return 'taken';
    }
}
