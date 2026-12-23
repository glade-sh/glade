public class Qn03 {
  public class Quote { }
  public static void m() {
    for (SObject s : [SELECT Id FROM Quote]) { }
  }
}
