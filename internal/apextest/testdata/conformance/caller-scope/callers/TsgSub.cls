public class TsgSub extends TsgInst implements Comparable {
  public Integer rank;
  public TsgSub(Integer n) { this.rank = n; }
  public String sub() { return 'sub:' + lone + lit + cnt; }
  public Integer compareTo(Object other) { return ((TsgSub) other).rank - (rank == null ? 0 : rank); }
}
