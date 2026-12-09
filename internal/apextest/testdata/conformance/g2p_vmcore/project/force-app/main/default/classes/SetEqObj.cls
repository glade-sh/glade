public class SetEqObj {
    public Integer v;
    public SetEqObj(Integer v) { this.v = v; }
    public Boolean equals(Object o) { return o instanceof SetEqObj && ((SetEqObj) o).v == v; }
}
