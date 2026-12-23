public class SoE4 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id, // x
      Nope__c FROM Account WHERE Id = :  zork];
  }
}
