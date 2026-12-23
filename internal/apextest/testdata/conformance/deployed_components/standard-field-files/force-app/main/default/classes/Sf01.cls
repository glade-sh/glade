public class Sf01 {
  public static void m() {
    List<Task> l = [SELECT Subject, WhoId FROM Task WHERE Subject = 'x'];
  }
}
