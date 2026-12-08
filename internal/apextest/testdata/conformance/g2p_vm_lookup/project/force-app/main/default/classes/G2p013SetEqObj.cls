public class G2p013SetEqObj {
    public Integer v;
    public G2p013SetEqObj(Integer v) { this.v = v; }
    public Boolean equals(Object o) { return o instanceof G2p013SetEqObj && ((G2p013SetEqObj) o).v == v; }
}
