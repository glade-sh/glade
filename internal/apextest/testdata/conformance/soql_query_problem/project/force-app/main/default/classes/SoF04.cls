public class SoF04 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<SObject> r = [SELECT Id FROM Account WHERE Name = 'a'AND Nope__c = 'b'];
  }
}
