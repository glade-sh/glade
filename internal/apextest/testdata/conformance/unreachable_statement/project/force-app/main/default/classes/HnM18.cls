public class HnM18 {
  static Integer go(Integer n, Boolean b) {
    try { return 1; } catch (Exception e) { n = 1; } finally { throw new DmlException(); }
  }
}
