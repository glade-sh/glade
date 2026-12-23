public class Qs05 {
  public static void m() {
    List<List<SObject>> l = [FIND 'x' RETURNING Quote(Id)];
  }
}
