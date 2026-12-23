public class Nca {
  public class Inn { }
  public static void m() {
    Inn q; List<Account> l = [SELECT Id FROM Account WHERE Id = :q];
  }
  public static void n() {
    Object o = Inn.SObjectType;
  }
}
