public class Uot04 {
    public void take(Object o) {}
    public Object give() {
        UotHost h = new UotHost();
        for (Object o : h.many) { }
        take(h.all());
        take(h.all()[0]);
        h.all().size();
        return null;
    }
}
