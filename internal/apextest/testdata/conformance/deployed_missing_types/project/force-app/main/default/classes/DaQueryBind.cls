public class DaQueryBind {
  public static void run() {
    Account x = nope;
    List<SObject> rows = [SELECT Id FROM Zed__c WHERE Id = :nope];
  }
}
