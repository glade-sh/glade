public class HnM15 {
  static Integer go(Integer n, Boolean b) {
    switch on n { when 1 { throw new DmlException(); } when else { try { n = 1; } finally { throw new DmlException(); } } }
  }
}
