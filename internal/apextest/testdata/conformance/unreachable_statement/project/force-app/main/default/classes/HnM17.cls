public class HnM17 {
  static Integer go(Integer n, Boolean b) {
    try { return 1; } finally { throw new DmlException(); }
  }
}
