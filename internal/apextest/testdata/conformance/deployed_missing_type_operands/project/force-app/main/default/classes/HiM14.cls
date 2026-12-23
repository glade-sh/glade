public class HiM14 {
  static Zork z;
  static String str(Zork z) { return null; }
  static void go() {
    Object o = [FIND 'ab' IN ALL FIELDS RETURNING Contact(Nope__c)].size() + str(z);
  }
}
