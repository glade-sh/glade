public class CompareChanges {
    static List<CompareChanges> changed;
    static Integer calls;
    static String edit;
    public Boolean equals(Object other) {
        calls++;
        if (calls == 1) {
            if (edit == 'clear') { changed.clear(); }
            if (edit == 'remove') { changed.remove(0); }
            if (edit == 'grow') { changed.add(new CompareChanges()); }
            if (edit == 'replace') { changed[1] = null; }
        }
        return true;
    }
    public Integer hashCode() { return 1; }
    public static String probe(Boolean left, Integer size, String op) {
        changed = new List<CompareChanges>();
        List<CompareChanges> other = new List<CompareChanges>();
        calls = 0;
        edit = op;
        for (Integer i=0; i<size; i++) { changed.add(new CompareChanges()); other.add(new CompareChanges()); }
        try {
            Boolean same = left ? (changed == other) : (other == changed);
            return 'same=' + same + ' calls=' + calls + ' size=' + changed.size();
        } catch (Exception ex) { return 'caught ' + ex.getTypeName() + ':' + ex.getMessage(); }
    }
}
