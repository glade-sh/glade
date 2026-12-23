public class HnG16 {
  static Integer n; static Boolean b;
  static Integer p { get {
    try { throw new DmlException(); } finally { throw new DmlException(); }
  } }
}
