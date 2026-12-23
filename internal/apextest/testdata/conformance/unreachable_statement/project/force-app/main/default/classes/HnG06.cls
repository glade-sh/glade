public class HnG06 {
  static Integer n; static Boolean b;
  static Integer p { get {
    try { throw new DmlException(); } catch (Exception e) { n = 1; }
  } }
}
