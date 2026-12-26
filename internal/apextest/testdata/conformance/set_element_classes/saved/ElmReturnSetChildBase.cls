public class ElmReturnSetChildBase {
    public virtual class Base { }
    public class Child extends Base { }
    public Set<Base> give() { return new Set<Child>(); }
    public String go() { return give() == null ? 'none' : 'taken'; }
}
