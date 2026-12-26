public class ElmAssignSetChildBase {
    public virtual class Base { }
    public class Child extends Base { }
    public String go() {
        Set<Child> given = new Set<Child>();
        Set<Base> kept = given;
        return 'taken';
    }
}
