public class Nc208 {
  public static void m() {
    Long q; List<Contact> l = [SELECT Id FROM Contact WHERE Birthdate = :q];
  }
}
