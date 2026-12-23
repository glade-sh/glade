public class HnG00 {
  static Integer n; static Boolean b;
  static Integer p { get {
    try { n = 1; } finally { throw new DmlException(); }
  } }
}
