public class DaQuery {
  public static void run() {
    Integer n = [SELECT count() FROM Zed__c];
    List<SObject> rows = [SELECT Id FROM Zed__c];
    String s = [SELECT Name FROM Zed__c].Name;
    System.debug([SELECT Id FROM Zed__c]);
    if ([SELECT count() FROM Zed__c] > 0) { return; }
    List<Account> a = [SELECT Id FROM Account WHERE Id IN (SELECT Account__c FROM Zed__c)];
    delete [SELECT Id FROM Zed__c];
    List<List<SObject>> f = [FIND 'x' RETURNING Zed__c(Id)];
  }
}
