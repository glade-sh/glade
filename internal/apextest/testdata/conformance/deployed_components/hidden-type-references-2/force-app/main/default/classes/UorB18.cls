public class UorB18 {
    public void take(Object o) {}
    public Object give() {
        UorHost.Hid w = null;
        { Object o = w; }
        { Integer w2 = 1; take(w2); take(w); }
        return null;
    }
}
