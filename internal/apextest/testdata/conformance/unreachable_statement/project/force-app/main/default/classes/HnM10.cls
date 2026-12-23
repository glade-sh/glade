public class HnM10 {
  static Integer go(Integer n, Boolean b) {
    try { try { n = 1; } finally { throw new DmlException(); } } finally { n = 2; }
  }
}
