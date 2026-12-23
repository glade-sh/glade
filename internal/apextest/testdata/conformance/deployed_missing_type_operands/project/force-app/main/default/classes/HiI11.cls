public class HiI11 {
  static Zork z;
  static String str(Zork z) { return null; }
  Object o = [SELECT Nope__c FROM Contact WHERE Name = :str(z)];
}
