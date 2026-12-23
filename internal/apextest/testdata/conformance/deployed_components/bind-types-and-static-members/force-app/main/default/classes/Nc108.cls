public class Nc108 {
  public static void m() {
    SObject q; List<Contact> l = [SELECT Id FROM Contact WHERE AccountId = :q];
  }
}
