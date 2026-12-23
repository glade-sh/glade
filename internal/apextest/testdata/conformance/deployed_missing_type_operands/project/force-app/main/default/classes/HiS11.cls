public class HiS11 {
  static Zork z;
  static String str(Zork z) { return null; }
  static Object o = [SELECT Nope__c FROM Contact WHERE Name = :str(z)];
}
