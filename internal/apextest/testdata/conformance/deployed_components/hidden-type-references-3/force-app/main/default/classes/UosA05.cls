public class UosA05 {
    public void take(Object o) {}
    public Object give() {
        UosHost h = new UosHost();
        take(UosHost.makeStatic());
        return null;
    }
}
