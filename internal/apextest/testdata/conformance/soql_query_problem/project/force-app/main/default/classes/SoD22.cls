public class SoD22 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE CreatedDate = LAST_N_DAYS:3 AND Nope__c = 'c'];
  }
}
