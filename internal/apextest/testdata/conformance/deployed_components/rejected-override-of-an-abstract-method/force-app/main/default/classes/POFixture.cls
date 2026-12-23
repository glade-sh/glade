public class POFixture {
 public abstract class Parent { public abstract Integer value(); }
 public class Child extends Parent {
  public override Integer value(Integer unused) { return 9; }
 }
 public static Integer run() { Parent p=new Child(); return p.value(); }
}
