public class SoD14 {
  public static void run() {
    Account a; Integer i; String s;
    List<SObject> r = [SELECT Id FROM Account WHERE (Name = 'a' OR Name = 'z') AND (Name = 'b' OR Nope__c = 'c')];
  }
}
