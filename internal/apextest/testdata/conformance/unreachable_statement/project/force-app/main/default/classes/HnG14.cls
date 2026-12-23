public class HnG14 {
  static Integer n; static Boolean b;
  static Integer p { get {
    switch on n { when 1 { throw new DmlException(); } when else { throw new DmlException(); } }
  } }
}
