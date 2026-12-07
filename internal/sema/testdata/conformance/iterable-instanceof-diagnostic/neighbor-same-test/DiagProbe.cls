@IsTest private class DiagProbe {
    public virtual class BaseClass {}
    public class SubClass extends BaseClass {}
    @IsTest static void probe() {
        List<BaseClass> values = new List<BaseClass>();
        Boolean b = values instanceof Iterable<BaseClass>;
        System.debug(b);
    }
}
