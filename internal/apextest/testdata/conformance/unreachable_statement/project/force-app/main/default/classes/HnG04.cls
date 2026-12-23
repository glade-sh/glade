public class HnG04 {
  static Integer n; static Boolean b;
  static Integer p { get {
    try { throw new DmlException(); } finally { n = 1; }
  } }
}
