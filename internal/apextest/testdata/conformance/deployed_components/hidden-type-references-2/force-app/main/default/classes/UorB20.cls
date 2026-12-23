public class UorB20 {
    public void take(Object o) {}
    public Object give() {
        UorHost.Hid w = null;
        switch on 1 { when 1 { take(w); } when else { take(w); } }
        return null;
    }
}
