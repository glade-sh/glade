public class UosA07 {
    public void take(Object o) {}
    public Object give() {
        UosHost h = new UosHost();
        take(h.pub.x);
        take(h.pub.y());
        h.pub.y();
        return null;
    }
}
