public class HaProp {
  static Zed__c z;
  public static Integer n { get { z.Name = 'a'; return z; } set { z = value; } }
  public static String s { get { return z; } set; }
  public class Inn extends Zork { public Integer q; }
  static void run() {
    Inn a = new Inn();
    a.q = 1;
    a.w = 2;
    Inn.st();
    a.zip().zap();
    Integer i = a.w;
    Object x = (Zork) a;
    Zork k = a;
    a = z;
    a = null;
    Boolean b = a instanceof Zork;
    b = a == z;
    take(a);
    a.w.v = 1;
    a.w.v();
    i = a.w.v;
    i = Inn.sf;
    x = new Inn(1);
    x = (Inn) x;
    x = a.q.w;
    a.w += 1;
    new Inn().w = 3;
    i = new Inn().w.v;
  }
  static void take(Account a) { }
}
