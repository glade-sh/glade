public class DaReturnDyn {
  public static List<Zed__c> run() {
    if (true) { return Database.query('SELECT Id FROM Zed__c'); }
    if (true) { return Database.queryWithBinds('SELECT Id FROM Zed__c', new Map<String,Object>(), AccessLevel.USER_MODE); }
    return new List<SObject>();
  }
}
