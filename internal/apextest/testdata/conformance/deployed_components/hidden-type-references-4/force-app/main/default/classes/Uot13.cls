public class Uot13 {
    public void take(Object o) {}
    public Object give() {
        UotHost h = new UotHost();
        try { take(1); } catch (UotHost.Hid e) { take(e); }
        switch on h.hue { when RED { take(1); } when else { } }
        switch on h.pub { when null { take(1); } when else { } }
        return null;
    }
}
