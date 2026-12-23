public class UosA10 {
    public void take(Object o) {}
    public Object give() {
        UosHost h = new UosHost();
        UosHost.Hid w = null;
        take(w.x);
        w.x = 1;
        Integer z = w.x;
        w.y();
        return null;
    }
}
