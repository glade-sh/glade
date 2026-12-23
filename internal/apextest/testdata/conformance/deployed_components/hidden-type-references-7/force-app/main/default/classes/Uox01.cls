public class Uox01 {
    public UovHost h;
    public void take(Object o) {}
    public void run(UovHost h) {
        take(h.pub.x);
        take(h . pub . x);
        take(h.pub /* c */ .x);
        take(h /* c */ .pub.x);
        take(this.h.pub.x);
        take(this . h . pub . x);
        /* lead */ take(h.pub.x);
        /* lead */ take(h.pub);
        take(1 /* mid */ + h.pub);
        take(h.pub.next.x);
        take(h.pub . next.x);
        take(h . pub.x);
        take(h.pub .x);
    }
}
