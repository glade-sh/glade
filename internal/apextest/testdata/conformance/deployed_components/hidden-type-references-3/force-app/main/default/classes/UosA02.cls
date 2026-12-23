public class UosA02 {
    public void take(Object o) {}
    public Object give() {
        UosHost h = new UosHost();
        take(UosHost.stat);
        take(UosHost.stat);
        return null;
    }
}
