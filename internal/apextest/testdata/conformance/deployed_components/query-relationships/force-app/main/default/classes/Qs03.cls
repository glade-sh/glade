public class Qs03 {
  public static void m() {
    for (SObject s : [SELECT Id FROM Quote]) { }
  }
}
