public class ViewOver {
    public static String which(ViewBase given) { return 'base'; }
    public static String which(ViewSub given) { return 'sub'; }
    public static String which(ViewFace given) { return 'face'; }
    public static String which(Object given) { return 'object'; }
    public static String rows(List<ViewBase> given) { return 'bases'; }
    public static String rows(List<ViewSub> given) { return 'subs'; }
    public static String records(List<SObject> given) { return 'records'; }
    public static String records(List<Account> given) { return 'accounts'; }
    public static String record(SObject given) { return 'record'; }
    public static String record(Account given) { return 'account'; }
}
