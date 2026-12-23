
public class UvtPlain {
    static void take(Object o) {}
    static void run() {
        UvtHost h;
        take(h.pub.x);
        take(h.priv.x);
    }
}
