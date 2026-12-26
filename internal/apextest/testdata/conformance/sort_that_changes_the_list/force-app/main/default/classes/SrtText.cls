public class SrtText implements Comparator<String> {
    public static List<String> rows;
    public static String change;
    public static Integer at;
    public static Integer calls;
    public static String seen;
    public static String pairs;
    public Integer compare(String a, String b) {
        called(a, b);
        return a.compareTo(b);
    }
    static void again() {
        change = 'none';
        rows.sort(new SrtText());
    }
    static void called(String a, String b) {
        calls++;
        pairs += a + b + ' ';
        if (calls == at) {
            seen += 'before ' + told();
            if (change == 'clear') {
                rows.clear();
            } else if (change == 'removeFirst') {
                rows.remove(0);
            } else if (change == 'removeLast') {
                rows.remove(rows.size() - 1);
            } else if (change == 'add') {
                rows.add('d');
            } else if (change == 'addFirst') {
                rows.add(0, 'd');
            } else if (change == 'addAll') {
                rows.addAll(new List<String>{ 'd', 'c' });
            } else if (change == 'setFirst') {
                rows.set(0, 'z');
            } else if (change == 'elementLast') {
                rows[rows.size() - 1] = 'z';
            } else if (change == 'sortAgain') {
                again();
            } else if (change == 'newList') {
                rows = new List<String>{ 'z' };
            } else if (change == 'fails') {
                throw new IllegalArgumentException('compare');
            }
            seen += ', after ' + told();
        }
    }
    static String text(String row) {
        return row;
    }
    public static String told() {
        String out = '';
        for (Integer i = 0; i < rows.size(); i++) {
            if (i < 4 || i >= rows.size() - 2) {
                out += text(rows[i]);
            }
        }
        return rows.size() + ' ' + out;
    }
    static void fill(Integer n) {
        rows = new List<String>();
        List<String> few = new List<String>{ 'c', 'a', 'b' };
        for (Integer i = 0; i < n; i++) {
            rows.add(n == 3 ? few[i] : String.valueOf(10 + Math.mod(i * 17, n)));
        }
    }
    public static String run(Integer n, String what, Integer callNumber) {
        fill(n);
        List<String> first = rows;
        change = what;
        at = callNumber;
        calls = 0;
        seen = '';
        pairs = '';
        String thrown = 'no exception';
        try {
            rows.sort(new SrtText());
        } catch (Exception e) {
            thrown = e.getTypeName() + ' ' + e.getMessage();
        }
        return thrown + ' | rows ' + told() + ' | ' + seen + (first === rows ? '' : ' | the sorted list ' + first.size() + ' ' + text(first[0]));
    }
    public static String order(Integer n) {
        run(n, 'none', 0);
        return calls + ' calls: ' + pairs.trim();
    }
}
