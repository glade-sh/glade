public class HeapSavedLists {
    // The list the program saves. Its trigger changes it once, on the way.
    public static List<Campaign> rows = new List<Campaign>();
    public static String change = '';
    public static void fill(Integer n) {
        for (Integer i = 0; i < n; i++) { rows.add(new Campaign(Name = 'c' + i, Description = HeapHolder.big(i))); }
    }
    public static void onSave() {
        if (change == 'clear') { rows.clear(); }
        if (change == 'shorten') { for (Integer i = rows.size() / 2; i > 0; i--) { rows.remove(0); } }
        if (change == 'shrink') { for (Campaign row : rows) { row.Description = null; } }
        change = '';
        // A program that reads its heap has it counted afresh, here without
        // what the list has lost.
        Integer seen = Limits.getHeapSize();
        seen++;
    }
}
