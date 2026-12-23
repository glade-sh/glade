public class HiM12 {
  static Zork z;
  static String str(Zork z) { return null; }
  static void go() {
    Integer n = [SELECT Id FROM Account WHERE Name = :str(z)].size();
  }
}
