public class WishHelper45 {
    public static void growShelf() { List<Integer> rows = (List<Integer>) WishShelf.kept.rows; rows.add(9); }
    public static void putShelf() { Map<String, Integer> named = (Map<String, Integer>) WishShelf.kept.named; named.put('n', 9); }
    public static void typedShelf() { WishShelf.kept.typed.add(9); }
    public static void growShelfOld() { List<Integer> rows = (List<Integer>) WishShelfOld.kept.rows; rows.add(9); }
    public static void putShelfOld() { Map<String, Integer> named = (Map<String, Integer>) WishShelfOld.kept.named; named.put('n', 9); }
    public static void typedShelfOld() { WishShelfOld.kept.typed.add(9); }
    public static void given(List<Integer> rows) { rows.add(9); }
}
