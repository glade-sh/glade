public class UorBEach {
    public void take(Object o) {}
    public void run() {
        for (UorHost.Hid w : new List<UorHost.Hid>()) {
            take(w);
            take(w);
        }
    }
}
