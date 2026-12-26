public class ElmArgumentValueChildBase {
    public virtual class Base { }
    public class Child extends Base { }
    public String take(Map<String, Base> values) { return 'taken'; }
    public String go() { return take(new Map<String, Child>()); }
}
