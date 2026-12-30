@IsTest public class NiCase {
  public static void pause() { Long t = System.currentTimeMillis(); while (System.currentTimeMillis() - t < 1200) {} }
  public static Case get(Id i) { return [SELECT Status, IsClosed, ClosedDate FROM Case WHERE Id = :i]; }
  public static String show(Case c, Datetime before) { return c.Status + ' IsClosed=' + c.IsClosed + ' ClosedDate=' + (c.ClosedDate == null ? 'null' : before == null ? 'set' : c.ClosedDate == before ? 'same as first close' : 'new value'); }
}
