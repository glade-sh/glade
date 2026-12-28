public class HitRows {
    // text: 'same' gives every record one literal, 'own' gives each its own text of 100 characters, 'none' a name only
    public static List<Account> make(Integer n, String text) {
        List<Account> rows = new List<Account>();
        for (Integer i = 0; i < n; i++) {
            Account a = new Account(Name = 'row ' + i);
            if (text == 'same') {
                a.Description = 'text of forty characters, the same length';
            } else if (text == 'own') {
                a.Description = ('' + (1000 + i)).repeat(25);
            }
            rows.add(a);
        }
        return rows;
    }

    public static String run(Integer n,String text) { Integer start = Limits.getHeapSize();
        List<Account> rows = HitRows.make(n, text);
        HitSeen.startHeap=start;
        HitSeen.active=true;
        Integer b=Limits.getHeapSize();
        insert rows;
        Integer a=Limits.getHeapSize();
        return HitSeen.report(b,a); }
    public String instanceSave(Integer n,String text) { Integer start = Limits.getHeapSize();
        List<Account> rows = HitRows.make(n, text);
        HitSeen.startHeap=start;
        HitSeen.active=true;
        Integer b=Limits.getHeapSize();
        insert rows;
        Integer a=Limits.getHeapSize();
        return HitSeen.report(b,a); }
    public static String relay(Integer n,String text) { return run(n,text); }
    public static String change(Integer n,String text,String action,Boolean editing) {
        Integer start=Limits.getHeapSize();
        List<Account> rows=make(n,text);
        if(editing) insert rows;
        HitSeen.startHeap=start;
        HitSeen.action=action;
        HitSeen.active=true;
        Integer b=Limits.getHeapSize();
        if(editing) update rows; else insert rows;
        Integer a=Limits.getHeapSize();
        return HitSeen.report(b,a);
    }
}
