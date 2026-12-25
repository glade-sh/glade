public class PikWide {
    public static String f(Object o) {
        return 'Object';
    }
    public static String f(SObject o) {
        return 'SObject';
    }
    public static String f(List<SObject> o) {
        return 'List<SObject>';
    }
    public static String f(Map<Id, SObject> o) {
        return 'Map<Id, SObject>';
    }
    public static String f(Long o) {
        return 'Long';
    }
}
