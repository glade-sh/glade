public class SoB12 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Id, (SELECT Id FROM Zorks__r), (SELECT Id FROM Zarks__r) FROM Account];
  }
}
