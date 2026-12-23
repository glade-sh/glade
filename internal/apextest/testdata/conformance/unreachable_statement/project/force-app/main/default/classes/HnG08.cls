public class HnG08 {
  static Integer n; static Boolean b;
  static Integer p { get {
    if (b) { throw new DmlException(); } else { throw new DmlException(); }
  } }
}
