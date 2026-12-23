public class HiM13 {
  static Zork z;
  static String str(Zork z) { return null; }
  static void go() {
    List<List<SObject>> x = [FIND :str(z) IN ALL FIELDS RETURNING Contact(Nope__c)];
  }
}
