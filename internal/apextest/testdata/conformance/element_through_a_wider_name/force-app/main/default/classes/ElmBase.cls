public virtual class ElmBase {
    public static String k(Object given) {
        return 'Object';
    }
    public static String k(ElmBase given) {
        return 'ElmBase';
    }
    public static String k(ElmSub given) {
        return 'ElmSub';
    }
    public static String bases(List<ElmBase> rows) {
        String out = k(rows[0]) + ' ' + k(rows.get(0));
        for (ElmBase row : rows) {
            out += ' ' + k(row);
        }
        return out;
    }
}
