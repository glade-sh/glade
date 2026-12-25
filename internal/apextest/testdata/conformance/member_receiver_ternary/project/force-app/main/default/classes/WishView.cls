public class WishView {
    public static String ternary(Boolean pick) {
        WishViewSub s = new WishViewSub(); WishViewBase b = s;
        return (pick ? s : b).f('x');
    }
    public static String exchanged(Boolean pick) {
        WishViewSub s = new WishViewSub(); WishViewBase b = s;
        return (pick ? b : s).f('x');
    }
    public static String chosen(WishViewSub given) { return 'sub'; }
    public static String chosen(WishViewBase given) { return 'base'; }
    public static String chosen(WishViewFace given) { return 'face'; }
    public static String chosen(Object given) { return 'object'; }
    public static String chosen(Integer given) { return 'integer'; }
    public static String chosen(Long given) { return 'long'; }
    public static String chosen(Decimal given) { return 'decimal'; }
    public static String chosen(Double given) { return 'double'; }
    public static String chosen(String given) { return 'text'; }
    public static String chosen(Id given) { return 'id'; }
    public static String chosen(SObject given) { return 'record'; }
    public static String chosen(Account given) { return 'account'; }
    public static String chosen(List<SObject> given) { return 'records'; }
    public static String chosen(List<Account> given) { return 'accounts'; }
    public static String chosen(List<WishViewSub> given) { return 'subs'; }
    public static String chosen(List<WishViewBase> given) { return 'bases'; }
    public static String chosen(Date given) { return 'date'; }
    public static String chosen(Datetime given) { return 'datetime'; }
}
