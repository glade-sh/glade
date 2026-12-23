public class Qn05 {
  public class Quote { }
  public static void m() {
    List<List<SObject>> l = [FIND 'x' RETURNING Quote(Id)];
  }
}
