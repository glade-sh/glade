public class Nc120 {
  public static void m() {
    Contact q; List<Contact> l = [SELECT Id FROM Contact WHERE Birthdate = :q];
  }
}
