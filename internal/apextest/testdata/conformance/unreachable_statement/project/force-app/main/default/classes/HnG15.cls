public class HnG15 {
  static Integer n; static Boolean b;
  static Integer p { get {
    switch on n { when 1 { throw new DmlException(); } when else { try { n = 1; } finally { throw new DmlException(); } } }
  } }
}
