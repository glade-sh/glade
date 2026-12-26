public class ElmReturnValueChildBase {
    public virtual class Base { }
    public class Child extends Base { }
    public Map<String, Base> give() { return new Map<String, Child>(); }
    public String go() { return give() == null ? 'none' : 'taken'; }
}
