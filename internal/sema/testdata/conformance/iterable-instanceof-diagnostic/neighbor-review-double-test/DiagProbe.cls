 @IsTest private class DiagProbe {
 public virtual class BaseClass {}
 public class SubClass extends BaseClass {}
 @IsTest static void probe() {
  List<SubClass> values = new List<SubClass>();
  Boolean b = values instanceof Iterable<BaseClass> && values instanceof Iterable<BaseClass>;
  System.debug(b);
 }
}
