public class Uot02 {
    public void take(Object o) {}
    public Object give() {
        UotHost h = new UotHost();
        take(h.hue);
        take(h.face);
        h.face.go();
        Boolean b = h.hue == null;
        return null;
    }
}
