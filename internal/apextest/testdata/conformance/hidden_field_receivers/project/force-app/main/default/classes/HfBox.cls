public class HfBox {
    public HfBase item = new HfSub();
    public HfBase prop { get { return new HfSub(); } }
    public static HfBase held = new HfSub();
    public HfBase make() { return new HfSub(); }
}
