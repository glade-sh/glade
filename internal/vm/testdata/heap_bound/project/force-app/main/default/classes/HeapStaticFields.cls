public class HeapStaticFields {
    public static Integer one;
    public static List<String> items = new List<String>{ 'first' };
    public static final String TEXT = 'constant '.repeat(200);
    public static Map<String, Integer> words = new Map<String, Integer>{ 'one' => 1, 'two' => 2, TEXT => 0 };
}
