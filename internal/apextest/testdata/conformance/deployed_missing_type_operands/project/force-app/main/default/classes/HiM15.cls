public class HiM15 {
  static Zork z;
  static String str(Zork z) { return null; }
  static void go() {
    List<Account> x = [FIND :str(z) IN ALL FIELDS RETURNING Account(Id)];
  }
}
