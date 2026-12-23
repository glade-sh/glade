public class UosA11 {
    public void take(Object o) {}
    public Object give() {
        UosHost h = new UosHost();
        UosHost.Hid w = h.pub;
        take(w);
        return null;
    }
}
