public class UosInit {
    UosHost.Hid w = null;
    Object o = w;
    Object p = this.w;
    static UosHost.Hid s = null;
    static Object q = s;
    UosHost.Hid c { get { return w; } set { w = value; } }
    static { s = null; Object z = s; }
    { w = null; }
    UosInit() { w = null; this.w = null; this.w.x = 1; }
    UosInit(Object o) { this(); Object z = c; UosInit.s = null; new UosInit(w); }
}
