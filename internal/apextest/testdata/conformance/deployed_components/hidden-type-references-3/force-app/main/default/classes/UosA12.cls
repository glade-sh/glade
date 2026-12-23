public class UosA12 {
    public void take(Object o) {}
    public Object give() {
        UosHost h = new UosHost();
        UosHost.Hid w = null;
        take((UosHost.Hid) w);
        take((UosHost.Hid) null);
        return null;
    }
}
