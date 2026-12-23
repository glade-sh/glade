public class SoF35 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Name,count(Id),Nope__c FROM Account GROUP BY Name,Nope__c];
  }
}
