public class Uot07 {
    public void take(Object o) {}
    public Object give() {
        UotHost h = new UotHost();
        take(h?.pub);
        take(h?.pub?.x);
        take(h.other?.pub);
        return null;
    }
}
