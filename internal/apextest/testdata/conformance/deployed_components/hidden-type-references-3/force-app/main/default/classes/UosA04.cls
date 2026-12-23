public class UosA04 {
    public void take(Object o) {}
    public Object give() {
        UosHost h = new UosHost();
        take(h.make());
        h.make();
        return null;
    }
}
