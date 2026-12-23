public class UorB14 {
    public void take(Object o) {}
    public Object give() {
        UorHost.Hid w = null;
        try { take(w); } catch (Exception e) { take(w); } finally { take(w); }
        return null;
    }
}
