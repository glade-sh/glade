public class HnM13 {
  static Integer go(Integer n, Boolean b) {
    if (b) { try { n = 1; } finally { throw new DmlException(); } } else { throw new DmlException(); }
  }
}
