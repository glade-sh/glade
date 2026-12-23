public class UosA20 {
    public void take(Object o) {}
    public Object give() {
        UosHost h = new UosHost();
        UosHost.Hid[] w = null;
        take(w[0]);
        take(w[0].x);
        take(w);
        return null;
    }
}
