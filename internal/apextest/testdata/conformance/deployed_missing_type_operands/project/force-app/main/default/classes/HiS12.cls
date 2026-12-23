public class HiS12 {
  static Zork z;
  static String str(Zork z) { return null; }
  static Integer n = [SELECT Id FROM Account WHERE Name = :str(z)].size();
}
