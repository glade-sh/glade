public class PikSelf {
    public static String f(Object o) {
        return 'Object';
    }
    public static String f(PikBase o) {
        return 'PikBase';
    }
    public static String f(PikSub o) {
        return 'PikSub';
    }
    public static String f(PikFace o) {
        return 'PikFace';
    }
}
