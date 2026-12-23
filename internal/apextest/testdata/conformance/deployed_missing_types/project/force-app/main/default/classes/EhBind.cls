public class EhBind {
  public static void run() {
    Zed__c z;
    List<Zed__c> zs;
    List<Account> a = [SELECT Id FROM Account WHERE Id = :z];
    a = [SELECT Id FROM Account WHERE Id IN :zs];
    a = [SELECT Id FROM Account WHERE Id = :zs[0].Id];
    a = [SELECT Id FROM Account WHERE Id = :mk()];
    a = [SELECT Id FROM Account WHERE Id = :mk().Id];
    a = [SELECT Id FROM Account LIMIT :zs.size()];
    a = [SELECT Nope__c FROM Account WHERE Id = :z.Id];
    SObject s = [SELECT Id FROM Zed__c WHERE Id = :z.Id];
    s = [SELECT Id FROM Zed__c WHERE Id = :z];
    s = [SELECT Id, (SELECT Id FROM Kids__r WHERE Id = :z.Id) FROM Zed__c];
    Object n = [SELECT Id FROM Zed__c][0].Name;
    n = [SELECT Id FROM Zed__c].size();
    zs = [SELECT Id FROM Zed__c];
    zs = [SELECT Id FROM Account];
    z = [SELECT Id FROM Account];
    for (Account q : [SELECT Id FROM Zed__c]) { }
    for (SObject q : [SELECT Id FROM Zed__c]) { }
    n = [FIND :z.Name RETURNING Account];
    n = [FIND 'x' RETURNING Account, Zed__c];
  }
  static Zed__c mk() { return null; }
}
