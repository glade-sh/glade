public class Rm00 {
  public static void m() {
    List<Contact> l = [SELECT Id, (SELECT Id FROM AccountContactRelations) FROM Contact];
  }
}
