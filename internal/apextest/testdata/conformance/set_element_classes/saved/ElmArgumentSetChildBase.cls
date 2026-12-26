public class ElmArgumentSetChildBase {
    public virtual class Base { }
    public class Child extends Base { }
    public String take(Set<Base> values) { return 'taken'; }
    public String go() { return take(new Set<Child>()); }
}
