public class UorBList {
    public void take(Object o) {}
    public void run() {
        List<UorHost.Hid> w = null;
        take(w);
        take(w);
        take(w[0]);
        w = null;
        w.size();
    }
}
