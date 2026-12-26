public class ElmEitherSetChildBase {
    public virtual class Base { }
    public class Child extends Base { }
    public String take(Set<Base> values) { return 'collection'; }
    public String take(Object values) { return 'object'; }
    public String go() { return take(new Set<Child>()); }
}
