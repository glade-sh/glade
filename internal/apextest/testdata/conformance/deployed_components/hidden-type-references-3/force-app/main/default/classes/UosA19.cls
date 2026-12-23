public class UosA19 {
    public void take(Object o) {}
    public Object give() {
        UosHost h = new UosHost();
        UosHost.Hid w = null;
        switch on w { when null { take(w); } when else { } }
        return null;
    }
}
