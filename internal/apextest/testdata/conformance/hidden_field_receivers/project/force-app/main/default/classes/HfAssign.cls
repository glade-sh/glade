public class HfAssign {
    static HfBase kept;
    HfBase own;
    public static String targets() {
        HfSub sub = new HfSub();
        HfBox box = new HfBox();
        List<HfBase> items = new List<HfBase>{ null };
        Map<String, HfBase> byName = new Map<String, HfBase>();
        HfAssign self = new HfAssign();
        HfSub narrow;
        HfBase base;
        return 'field=' + (box.item = sub).state + ',static=' + (kept = sub).state + ',otherStatic=' + (HfBox.held = sub).state + ',index=' + (items[0] = sub).state + ',instance=' + self.viaThis(sub) + ',bare=' + self.viaBare(sub) + ',chain=' + (base = narrow = sub).state + ',inner=' + (narrow = sub).state;
    }
    String viaThis(HfSub sub) { return (this.own = sub).state; }
    String viaBare(HfSub sub) { return (own = sub).state; }
    static String take(HfBase b) { return 'base'; }
    static String take(HfSub s) { return 'sub'; }
    public static String overloads() {
        HfSub sub = new HfSub();
        HfBase base;
        HfBox box = new HfBox();
        return 'local=' + take(base = sub) + ',field=' + take(box.item = sub);
    }
}
