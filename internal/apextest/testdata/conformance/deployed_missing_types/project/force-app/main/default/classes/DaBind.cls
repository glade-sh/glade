public class DaBind {
  public static void run() {
    Zed__c z;
    List<Account> a = [SELECT Id FROM Account WHERE Id = :z.Id];
    List<Account> b = [SELECT Id FROM Account WHERE Id = :z.Parent__r.Id AND Name = :z.Name];
    List<Account> c = [SELECT Id FROM Account WHERE Id IN :new Map<Id, Zed__c>().keySet()];
  }
}
