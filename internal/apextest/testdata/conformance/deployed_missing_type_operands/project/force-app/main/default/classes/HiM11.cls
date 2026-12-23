public class HiM11 {
  static Zork z;
  static String str(Zork z) { return null; }
  static void go() {
    Object o = [SELECT Nope__c FROM Contact WHERE Name = :str(z)];
  }
}
