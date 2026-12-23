public class HcQ45 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id, (SELECT Id FROM Contacts LIMIT 1) FROM Account];
    Integer zz = 'x';
  }
}
