public class SwpIterableList {
  public virtual class BaseClass {}
  public class SubClass extends BaseClass {}
  public void run() {
    List<SubClass> subClasses = new List<SubClass>();
    Boolean b = subClasses instanceof Iterable<BaseClass>;
    System.debug(b);
  }
}
