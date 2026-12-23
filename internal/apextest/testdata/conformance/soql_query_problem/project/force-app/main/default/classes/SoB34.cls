public class SoB34 {
  public static void run() {
    Account a; Integer i;
    List<SObject> r = [SELECT Owner.Nope__c, Parent.Nada__c FROM Account];
  }
}
