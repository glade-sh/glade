public class UosA13 {
    public void take(Object o) {}
    public Object give() {
        UosHost h = new UosHost();
        UosHost.Hid a = null, b = a;
        take(b);
        return null;
    }
}
