public class ElmArgumentListChildBase {
    public virtual class Base { }
    public class Child extends Base { }
    public String take(List<Base> values) { return 'taken'; }
    public String go() { return take(new List<Child>()); }
}
