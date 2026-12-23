public class HnG09 {
  static Integer n; static Boolean b;
  static Integer p { get {
    try { n = 1; } finally { if (b) { throw new DmlException(); } else { throw new DmlException(); } }
  } }
}
