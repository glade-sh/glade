public class ElmAssignValueChildBase {
    public virtual class Base { }
    public class Child extends Base { }
    public String go() {
        Map<String, Child> given = new Map<String, Child>();
        Map<String, Base> kept = given;
        return 'taken';
    }
}
