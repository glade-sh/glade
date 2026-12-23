public class Upb05 {
    public void run(UpbHost h) {
        Object o = h.state;
        h.state = null;
        o = UpbHost.cache;
        UpbHost.cache = null;
        o = h.plain;
        h.plain = 1;
        h.state.name();
        h.active = null;
    }
}
