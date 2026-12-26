public class ElmReturnListChildBase {
    public virtual class Base { }
    public class Child extends Base { }
    public List<Base> give() { return new List<Child>(); }
    public String go() { return give() == null ? 'none' : 'taken'; }
}
