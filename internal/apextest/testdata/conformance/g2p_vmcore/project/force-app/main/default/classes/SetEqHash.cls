public class SetEqHash {
    public Integer v;
    public SetEqHash(Integer v) { this.v = v; }
    public Boolean equals(Object o) { return o instanceof SetEqHash && ((SetEqHash) o).v == v; }
    public Integer hashCode() { return v; }
}
