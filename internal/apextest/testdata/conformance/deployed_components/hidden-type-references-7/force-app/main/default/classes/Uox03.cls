public class Uox03 {
    public UovHost.Hid p {
        get { Integer i = 'a'; return null; }
        set { Integer i = 'a'; nope(); }
    }
    public Object q { get { return p; } set { p = null; } }
    { p = null; Object o = p; }
    static { UovHost.stat = null; Object o = UovHost.stat; Object m = UovHost.makeStatic(); }
    public Object f = new UovHost().make();
    public Object g = new List<UovHost.Hid>{ null };
    public List<UovHost.Hid> l = null;
    public UovHost.Hid[] arr = nope;
}
