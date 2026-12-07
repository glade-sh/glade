public class SwpPrivateOverride {
  public virtual class Parent {
    private String who() { return 'PARENT'; }
    public String callIt() { return who(); }
  }
  public class Child extends Parent {
    public String who() { return 'CHILD'; }
  }
}
