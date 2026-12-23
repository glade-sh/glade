public class HiI12 {
  static Zork z;
  static String str(Zork z) { return null; }
  Integer n = [SELECT Id FROM Account WHERE Name = :str(z)].size();
}
