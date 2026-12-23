public class HnG07 {
  static Integer n; static Boolean b;
  static Integer p { get {
    try { return 1; } finally { n = 1; }
  } }
}
