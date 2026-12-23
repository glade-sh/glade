public class UorBParam {
    public void take(Object o) {}
    public void run(UorHost.Hid w) {
        take(w);
        take(w);
        w = null;
    }
}
