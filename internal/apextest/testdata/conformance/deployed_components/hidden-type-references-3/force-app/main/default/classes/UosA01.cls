public class UosA01 {
    public void take(Object o) {}
    public Object give() {
        UosHost h = new UosHost();
        take(h.pub);
        take(h.pub);
        return null;
    }
}
