public class HnG10 {
  static Integer n; static Boolean b;
  static Integer p { get {
    try { try { n = 1; } finally { throw new DmlException(); } } finally { n = 2; }
  } }
}
