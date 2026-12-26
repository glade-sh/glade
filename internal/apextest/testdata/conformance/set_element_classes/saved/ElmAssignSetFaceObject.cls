public class ElmAssignSetFaceObject {
    public interface Face { }
    public class Leaf implements Face { }
    public String go() {
        Set<Face> given = new Set<Face>();
        Set<Object> kept = given;
        return 'taken';
    }
}
