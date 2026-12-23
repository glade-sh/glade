public class Fz148 {
  public static void m() {
    List<Case> l = [SELECT Id FROM Case WHERE toLabel(Status) = 'x'];
  }
}
