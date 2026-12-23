public class HnM04 {
  static Integer go(Integer n, Boolean b) {
    try { throw new DmlException(); } finally { n = 1; }
  }
}
