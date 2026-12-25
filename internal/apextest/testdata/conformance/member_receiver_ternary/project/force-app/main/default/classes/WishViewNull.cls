public class WishViewNull {
    public static String coalesce(Boolean pick) {
        WishViewSub s = new WishViewSub(); WishViewSub none; WishViewBase b = s;
        return ((pick ? s : none) ?? b).f('x');
    }
    public static String exchanged(Boolean pick) {
        WishViewSub s = new WishViewSub(); WishViewBase none; WishViewBase b = s;
        return ((pick ? b : none) ?? s).f('x');
    }
}
