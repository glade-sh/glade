public class HnG17 {
  static Integer n; static Boolean b;
  static Integer p { get {
    try { return 1; } finally { throw new DmlException(); }
  } }
}
