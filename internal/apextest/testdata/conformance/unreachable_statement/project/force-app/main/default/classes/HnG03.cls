public class HnG03 {
  static Integer n; static Boolean b;
  static Integer p { get {
    try { n = 1; } finally { return 1; }
    n = 2;
  } }
}
