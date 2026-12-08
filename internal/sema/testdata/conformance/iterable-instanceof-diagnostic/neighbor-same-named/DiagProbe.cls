public class DiagProbe {
    public virtual class BaseClass {}
    public class SubClass extends BaseClass {}
    public void probe() {
        List<BaseClass> values = new List<BaseClass>();
        Boolean b = values instanceof Iterable<BaseClass>;
        System.debug(b);
    }
}
