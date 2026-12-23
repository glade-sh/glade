public class DaLocalQuery {
  public static void run() {
    Zed__c z = [SELECT Id, Name FROM Zed__c LIMIT 1];
    System.debug(z.Parent__r.Name);
    System.debug(z.Parent__r.Parent__r.Name);
    System.debug(z.getSObject('Parent__r'));
  }
}
