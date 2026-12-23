public class SoG5 {
  public static void run() {
    Account a; Integer i; String s; Set<Id> ids;
    List<List<SObject>> r = [FIND 'a' RETURNING Account(Zork__r.Name)];
  }
}
