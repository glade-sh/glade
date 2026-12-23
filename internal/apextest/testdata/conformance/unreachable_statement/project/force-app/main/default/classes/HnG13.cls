public class HnG13 {
  static Integer n; static Boolean b;
  static Integer p { get {
    if (b) { try { n = 1; } finally { throw new DmlException(); } } else { throw new DmlException(); }
  } }
}
