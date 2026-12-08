@IsTest
private class IterableList {
    // G-59-60-07: a List data type implementing Iterable fails to
    // compile from 60.0.
    public virtual class BaseClass {}
    public class SubClass extends BaseClass {}
    @IsTest
    static void probe() {
        List<SubClass> subClasses = new List<SubClass>();
        Boolean b = subClasses instanceof Iterable<BaseClass>;
        System.assert(false, 'ITER_OBS|instanceof=' + b);
    }
}
