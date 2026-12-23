public class UorB13 {
    public void take(Object o) {}
    public Object give() {
        UorHost.Hid w = null;
        for (Integer i = 0; i < 2; i++) { take(w); }
        while (w != null) { take(w); }
        return null;
    }
}
