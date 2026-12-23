public class UorB03 {
    public void take(Object o) {}
    public Object give() {
        UorHost.Hid w = null;
        take(w);
        take(w);
        this.take(w);
        return null;
    }
}
