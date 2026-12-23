public class Nc119 {
  public static void m() {
    Contact q; List<Contact> l = [SELECT Id FROM Contact WHERE AccountId = :q];
  }
}
