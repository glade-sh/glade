public class Fz147 {
  public static void m() {
    List<AccountHistory> l = [SELECT Id FROM AccountHistory WHERE toLabel(Field) = 'x'];
  }
}
