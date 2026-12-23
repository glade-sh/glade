public class HnR03 {
  static void go() {
    Account a; List<List<Integer>> l;
    System.runAs(a) { ++l[0][0]; }
  }
}
