public class DaForEach {
  public static void run() {
    List<SObject> src;
    for (Zed__c z : src) {
      System.debug(z.Name);
    }
    for (Zed__c q : [SELECT Id FROM Zed__c]) {
      System.debug(q.Id);
    }
    for (List<Zed__c> qs : [SELECT Id FROM Zed__c]) {
      System.debug(qs.size());
    }
  }
}
