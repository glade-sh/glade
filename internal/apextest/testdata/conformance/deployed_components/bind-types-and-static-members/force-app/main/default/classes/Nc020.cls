public class Nc020 {
  public static void m() {
    Nci q; List<Contact> l = [SELECT Id FROM Contact WHERE AccountId = :q];
  }
}
