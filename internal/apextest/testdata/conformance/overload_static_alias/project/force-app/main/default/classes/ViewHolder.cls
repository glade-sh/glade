public class ViewHolder {
    public static ViewSub kept = new ViewSub();
    public static ViewSub prop { get; set; }
    public static ViewBase wide = new ViewSub();
    public static ViewFace face = new ViewSub();
    public static Object thing = new ViewSub();
    public static List<ViewSub> rows = new List<ViewSub>{ new ViewSub() };
    public static List<Account> accounts = new List<Account>{ new Account() };
    public static Account account = new Account();
    public ViewSub held = new ViewSub();
    public static void grow(ViewBase given) { given.touch(); }
    public static void growRows(List<ViewBase> given) { given.add(new ViewSub()); }
}
