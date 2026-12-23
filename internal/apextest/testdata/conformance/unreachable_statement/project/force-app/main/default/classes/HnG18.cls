public class HnG18 {
  static Integer n; static Boolean b;
  static Integer p { get {
    try { return 1; } catch (Exception e) { n = 1; } finally { throw new DmlException(); }
  } }
}
