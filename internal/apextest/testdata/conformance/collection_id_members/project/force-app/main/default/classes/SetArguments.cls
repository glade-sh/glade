public class SetArguments {
    public static String numbers() {
        Set<Long> longs = new Set<Long>{1L,2L};
        Set<Decimal> decimals = new Set<Decimal>{1,2.0};
        Set<Double> doubles = new Set<Double>{1.0,2.5};
        Set<Object> objects = new Set<Object>{1L};
        return '' + longs.contains(1) + '/' + longs.remove(1) + '/' + longs.size()
            + ' ' + decimals.contains(1) + '/' + decimals.remove(1) + '/' + decimals.contains(2) + '/' + decimals.remove(2) + '/' + decimals.size()
            + ' ' + doubles.contains(1) + '/' + doubles.remove(1) + '/' + doubles.contains(2.5) + '/' + doubles.remove(2.5) + '/' + doubles.size()
            + ' ' + objects.contains(1) + '/' + objects.remove(1) + '/' + objects.size();
    }
    private static String compare(Set<Object> a, Set<Object> b) {
        Map<Set<Object>,Integer> m = new Map<Set<Object>,Integer>{a=>1};
        String r = '' + m.get(a) + '/' + m.get(b) + '/' + (a == b);
        return r + '/' + m.get(a) + '/' + m.get(b) + '/' + m.remove(b) + '/' + m.size();
    }
    public static String setKeys() {
        String s = String.valueOf(UserInfo.getUserId()).substring(0,15);
        Id k = s;
        String f = String.valueOf(k);
        return compare(new Set<Object>{k}, new Set<Object>{f}) + ' '
            + compare(new Set<Object>{f}, new Set<Object>{k}) + ' '
            + compare(new Set<Object>{k,1}, new Set<Object>{1,f}) + ' '
            + compare(new Set<Object>{k,1}, new Set<Object>{k,1}) + ' '
            + compare(new Set<Object>{k}, new Set<Object>{s}) + ' '
            + compare(new Set<Object>{f,1}, new Set<Object>{1,f});
    }
}
