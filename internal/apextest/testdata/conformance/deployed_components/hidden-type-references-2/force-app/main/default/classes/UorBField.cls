public class UorBField {
    UorHost.Hid w;
    public void take(Object o) {}
    public void run() {
        take(w);
        take(this.w);
        w = null;
    }
}
