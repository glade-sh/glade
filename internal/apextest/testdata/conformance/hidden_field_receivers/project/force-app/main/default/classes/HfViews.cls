public class HfViews {
    static Map<Type, List<HfBase>> stacks = new Map<Type, List<HfBase>>();
    static HfBase make() { return new HfSub(); }
    static HfSub narrow() { return new HfSub(); }
    static HfBase pass(HfBase b) { return b; }
    public static String calls() {
        HfBox box = new HfBox();
        return 'static=' + make().state + ',instance=' + box.make().state + ',passed=' + pass(new HfSub()).state + ',narrow=' + narrow().state;
    }
    public static String containers() {
        List<HfBase> items = new List<HfBase>{ new HfSub() };
        Map<String, HfBase> byName = new Map<String, HfBase>{ 'a' => new HfSub() };
        List<HfSub> subs = new List<HfSub>{ new HfSub() };
        List<HfBase> widened = subs;
        String looped = '';
        for (HfBase one : subs) { looped = one.state; }
        return 'index=' + items[0].state + ',get=' + items.get(0).state + ',map=' + byName.get('a').state + ',loop=' + looped + ',widened=' + widened[0].state + ',subs=' + subs[0].state;
    }
    public static String members() {
        HfBox box = new HfBox();
        HfSub sub = new HfSub();
        HfBase base;
        return 'field=' + box.item.state + ',prop=' + box.prop.state + ',held=' + HfBox.held.state + ',assigned=' + (base = sub).state + ',ternary=' + (sub != null ? base : null).state + ',safe=' + box.item?.state + ',cast=' + ((HfBase)sub).state;
    }
    public static String writes() {
        HfSub sub = new HfSub();
        pass(sub).state = 'viaCall';
        List<HfBase> items = new List<HfBase>{ sub };
        items[0].state += '+index';
        return 'sub=' + sub.state + ',base=' + ((HfBase)sub).state;
    }
    public static String stored() {
        Type key = HfSub.class;
        HfSub one = new HfSub();
        List<HfBase> stack = stacks.get(key);
        if (stack == null) { stacks.put(key, stack = new List<HfBase>()); }
        stack.add(one);
        return 'size=' + stacks.get(key).size() + ',state=' + stacks.get(key)[0].state + ',own=' + one.state;
    }
}
