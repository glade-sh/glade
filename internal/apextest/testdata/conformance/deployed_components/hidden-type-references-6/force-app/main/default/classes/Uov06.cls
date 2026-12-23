public class Uov06 {
    public UovHost.Hid p { get { return nope; } set { p = value; take(value); } }
    public UovHost.Hid q { get; private set; }
    public void take(Object o) {}
    public UovHost.Hid ret() { return nope; }
    public UovHost.Hid ret2() { Integer i = 'a'; return null; }
    public void par(UovHost.Hid h) { take(h); Integer i = 'a'; }
    public void run() {
        take(p);
        take(this.q);
        take(ret());
        par(null);
    }
}
