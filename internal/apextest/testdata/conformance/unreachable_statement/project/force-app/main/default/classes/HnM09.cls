public class HnM09 {
  static Integer go(Integer n, Boolean b) {
    try { n = 1; } finally { if (b) { throw new DmlException(); } else { throw new DmlException(); } }
  }
}
