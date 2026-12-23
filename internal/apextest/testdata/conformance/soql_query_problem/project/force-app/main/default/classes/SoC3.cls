public class SoC3 {
  public static void run() {
    Account a; Integer i;
    for (Account x : [SELECT Nope__c, Nada__c FROM Account]) { String s = x.Nope__c; }
  }
}
