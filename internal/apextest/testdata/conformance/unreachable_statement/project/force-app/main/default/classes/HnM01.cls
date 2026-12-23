public class HnM01 {
  static Integer go(Integer n, Boolean b) {
    try { n = 1; } finally { throw new DmlException(); }
    n = 2;
  }
}
