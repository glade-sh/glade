public class Uot03 {
    public void take(Object o) {}
    public Object give() {
        UotHost h = new UotHost();
        take(h.many);
        take(h.many[0]);
        take(h.many[0].x);
        take(h.many.size());
        take(h.named);
        take(h.named.get('a'));
        h.many = null;
        return null;
    }
}
