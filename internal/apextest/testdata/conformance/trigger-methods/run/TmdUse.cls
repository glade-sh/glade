public virtual class TmdUse {
  public class OopsException extends Exception { }
  public class Part { public String tag; }
  public enum Kind { A, B }
  public static String log = '';
  public Integer n;
  public TmdUse(Integer n) { this.n = n; }
  public Integer twice() { return n * 2; }
  public static String seen() { return 'seen' + Trigger.new.size(); }
  public static void boom() {
    Integer z = 1 / 0;
  }
}
