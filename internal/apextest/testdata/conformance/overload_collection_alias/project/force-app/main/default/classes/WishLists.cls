public class WishLists {
    static String over(WishListBase g) { return 'b'; }
    static String over(WishListSub g) { return 's'; }
    static String over(List<WishListBase> g) { return 'B'; }
    static String over(List<WishListSub> g) { return 'S'; }
    static String over(SObject g) { return 'r'; }
    static String over(Account g) { return 'a'; }
    static String over(List<SObject> g) { return 'R'; }
    static String over(List<Account> g) { return 'A'; }
    static void empty(WishBox box) { }
    static Integer reads(WishBox box) { return box.subs.size(); }
    static void grows(WishBox box) { box.bases.add(new WishListSub()); }
    static void puts(Map<String, SObject> given) { given.put('n', new Account()); }
    public static String run(String call) {
        List<WishListSub> subs = new List<WishListSub>{ new WishListSub() };
        List<WishListBase> bases = subs;
        WishBoxSub box = new WishBoxSub(); box.subs = subs; box.bases = bases;
        if (call == 'empty') { empty(box); }
        if (call == 'reads') { reads(box); }
        if (call == 'grows') { grows(box); }
        return over(bases) + over(subs) + over(bases[0]) + over(subs[0]) + over(bases.get(0));
    }
    public static String fields() {
        List<WishListSub> subs = new List<WishListSub>{ new WishListSub() };
        WishBoxSub box = new WishBoxSub(); box.subs = subs; box.bases = subs;
        grows(box);
        return over(box.bases) + over(box.subs) + over(box.bases[0]) + over(box.subs[0]) + over(box.bases.get(0));
    }
    public static String records() {
        List<Account> narrow = new List<Account>{ new Account() };
        List<SObject> wide = narrow;
        wide.add(new Account());
        String out = over(wide) + over(narrow) + over(wide[0]) + over(narrow[0]) + over(wide.get(0));
        for (SObject each : narrow) { out += over(each); break; }
        for (Account each : (List<Account>) wide) { out += over(each); break; }
        return out;
    }
    public static String maps() {
        Map<String, Account> narrow = new Map<String, Account>{ 'k' => new Account() };
        Map<String, SObject> wide = narrow;
        puts(narrow);
        return over(wide.get('k')) + over(narrow.get('k')) + over(wide.values()) + over(narrow.values()) + over(wide.values()[0]) + over(narrow.values()[0]);
    }
    public static String nested() {
        List<List<WishListBase>> all = new List<List<WishListBase>>();
        List<WishListSub> subs = new List<WishListSub>{ new WishListSub() };
        all.add(subs);
        return over(all[0]) + over(subs) + over(all[0][0]) + over(subs[0]);
    }
    public static String copies() {
        List<WishListSub> subs = new List<WishListSub>{ new WishListSub() };
        List<WishListBase> bases = subs;
        return over(bases.clone()) + over(subs.clone()) + over((List<WishListBase>) subs);
    }
}
