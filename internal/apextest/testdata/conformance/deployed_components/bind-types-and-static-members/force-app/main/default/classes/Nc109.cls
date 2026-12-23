public class Nc109 {
  public static void m() {
    SObject q; List<Contact> l = [SELECT Id FROM Contact WHERE Birthdate = :q];
  }
}
