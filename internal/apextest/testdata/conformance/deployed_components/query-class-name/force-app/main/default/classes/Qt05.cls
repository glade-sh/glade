public class Qt05 {
  public static void m() {
    List<List<SObject>> l = [FIND 'x' RETURNING Quote(Id)];
  }
}
