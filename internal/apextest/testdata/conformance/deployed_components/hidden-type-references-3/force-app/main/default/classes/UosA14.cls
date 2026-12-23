public class UosA14 {
    public void take(Object o) {}
    public Object give() {
        UosHost h = new UosHost();
        for (UosHost.Hid a = null, b = null; a == b; a = b) { take(a); }
        return null;
    }
}
