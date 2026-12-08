public class G2p013SetEqHash {
    public Integer v;
    public G2p013SetEqHash(Integer v) { this.v = v; }
    public Boolean equals(Object o) { return o instanceof G2p013SetEqHash && ((G2p013SetEqHash) o).v == v; }
    public Integer hashCode() { return v; }
}
