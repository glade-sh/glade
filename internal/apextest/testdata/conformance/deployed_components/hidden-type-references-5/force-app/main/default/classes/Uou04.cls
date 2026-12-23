public class Uou04 {
    public void take(Object o) {}
    public Object give() {
        UouHost h = new UouHost();
        return h.pub;
    }
    public void thrown(UouHost h) {
        throw h.pub;
    }
    public Integer number(UouHost h) {
        return null;
    }
}
