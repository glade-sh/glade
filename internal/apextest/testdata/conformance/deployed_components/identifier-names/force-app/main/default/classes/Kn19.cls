public class Kn19 {
  public static void m() {
    Quote q; List<SObject> l = [SELECT Id FROM Account WHERE Id = :q];
  }
}
