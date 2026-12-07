public class DiagProbe {
    public virtual class BaseClass {}
    public class SubClass extends BaseClass {}
    public void probe() {
        List<SubClass> values = new List<SubClass>();
        Boolean b = values instanceof Iterable<BaseClass> && true;
        System.debug(b);
    }
}
