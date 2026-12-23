public class Nc043 {
  public static void m() {
    String q; List<Contact> l = [SELECT Id FROM Contact WHERE Birthdate = :q];
  }
}
