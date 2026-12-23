@IsTest
public class LhRvHelperTestUtil {
    public static List<SObject> deepCopies(List<SObject> items) {
        return items.deepClone(false, false, false);
    }
}
