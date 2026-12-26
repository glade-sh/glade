public class ElmAssignListChildBase {
    public virtual class Base { }
    public class Child extends Base { }
    public String go() {
        List<Child> given = new List<Child>();
        List<Base> kept = given;
        return 'taken';
    }
}
