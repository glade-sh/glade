public class HnG05 {
  static Integer n; static Boolean b;
  static Integer p { get {
    try { throw new DmlException(); } catch (Exception e) { throw new DmlException(); } finally { n = 1; }
  } }
}
