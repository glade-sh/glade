public class Uoy03 {
    public void take(Object v) {}
    public void run(UoyHost h) {
        take(h.pub.next . x);
        take(h . pub.next.x);
        take(h.pub . next.x);
        h.pub.next . x = 1;
        h.pub.next.next . x = 1;
        take(h.pub.next . next.x);
        take(h.o.pub . next.x);
        take(h.o . pub.next.x);
        try { take(1); } catch (Account e) { take(2); }
        try { take(1); } catch (Integer e)
        {
            take(2);
        }
        try { take(1); } catch (UoyHost e /* c */) /* d */ { take(2); }
        try { take(1); } catch (Nope e) { take(2); }
        try { take(1); } catch (DmlException e) { take(2); } catch (DmlException f) { take(3); }
        try { take(1); } catch (Exception e) { take(2); } catch (DmlException f) { take(3); }
    }
}
