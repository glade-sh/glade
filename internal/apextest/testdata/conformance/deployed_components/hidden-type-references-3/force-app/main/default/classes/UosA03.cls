public class UosA03 {
    public void take(Object o) {}
    public Object give() {
        UosHost h = new UosHost();
        take(h.prop);
        return null;
    }
}
